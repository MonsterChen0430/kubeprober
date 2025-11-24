// Copyright (c) 2021 Terminus, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-logr/logr"
	"gitlab.myhexin.com/k8s/kubeprober/apistructs"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	proxyclient "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/proxy-client"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/converter"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/dao"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/models"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/retry"
	"k8s.io/klog"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

// ProbeTaskReconciler reconciles a Task object
type ProbeTaskReconciler struct {
	client.Client
	Scheme                 *runtime.Scheme
	Log                    logr.Logger
	Namespace              string
	EnableProbeTaskTimeout bool
	ProbeTaskResult        kubeproberv1.ProbeTaskComplete //不是协程安全的，不允许有重复的ProbeTask.Name
	Recorder               record.EventRecorder
	ExecutionDAO           *dao.ProbeExecutionDAO
	ProxyConfig            *proxyclient.ProxyConfig // 代理服务配置，如果为 nil 则使用 tunnel
}

//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=taskrecord,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=taskrecord/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=taskrecord/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the probe closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Probe object against the actual probe state, and then
// perform operations to make the probe state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.8.3/pkg/reconcile
func (r *ProbeTaskReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var task kubeproberv1.ProbeTask
	if err := r.Get(ctx, req.NamespacedName, &task); err != nil {
		klog.Error(err)
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	customFinalizerName := "kubeperober.erda.cloud/finalizer"
	if task.ObjectMeta.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(&task, customFinalizerName) {
			controllerutil.AddFinalizer(&task, customFinalizerName)
			if err := r.Update(ctx, &task); err != nil {
				return ctrl.Result{}, err
			}
		}
	} else {
		if controllerutil.ContainsFinalizer(&task, customFinalizerName) {
			if err := r.deleteAllRelateResource(ctx, &task); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(&task, customFinalizerName)
			if err := r.Update(ctx, &task); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	if task.Status.State == "" {
		// 初始化任务状态，防止agent-cluster探针项完成时触发的state修改，出现重复创建探针
		now := metav1.Now()
		task.Status.StartTime = &now
		task.Status.State = kubeproberv1.STATE_INIT
		if er := r.Status().Update(ctx, &task); er != nil {
			klog.Error(er)
			return ctrl.Result{}, nil
		}

		// 创建任务时立即写入 MySQL 记录
		if r.ExecutionDAO != nil {
			executionRecordName := converter.GenerateExecutionRecordName(task.Name, task.CreationTimestamp.Time)
			record := converter.ConvertProbeTaskToExecutionRecord(&task, executionRecordName)
			if err := r.ExecutionDAO.CreateExecutionRecord(record); err != nil {
				klog.Errorf("Failed to create execution record in MySQL for task %s: %v", task.Name, err)
			} else {
				klog.V(1).Infof("Created execution record in MySQL: %s", executionRecordName)
			}
		}

		var patch []byte
		var err error

		// 通过agent在各个集群创建Probe和ProbeReport
		if err := r.CreateProbeAndReport(ctx, &task); err != nil {
			klog.Error(err)
			task.Status.State = kubeproberv1.STATE_FAILURE
			if patch, err = json.Marshal(task); err != nil {
				klog.Error(err, "update ProbeTask status error")
				return ctrl.Result{}, err
			}
			if err = r.Status().Patch(ctx, &task, client.RawPatch(types.MergePatchType, patch)); err != nil {
				klog.Error(err, "update ProbeTask status error")
				return ctrl.Result{}, err
			}
			// 更新 MySQL 状态为失败
			if r.ExecutionDAO != nil {
				r.syncTaskStatusToMySQL(ctx, &task)
			}
			return ctrl.Result{}, nil
		}
		// 任务下发成功，初始化 State ，并更新 ProbeTask
		task.Status.State = kubeproberv1.STATE_RUNNING
		if patch, err = json.Marshal(task); err != nil {
			return ctrl.Result{}, err
		}
		if err = r.Status().Patch(ctx, &task, client.RawPatch(types.MergePatchType, patch)); err != nil {
			klog.Error(err, "update ProbeTask status error")
			return ctrl.Result{}, err
		}
		// 更新 MySQL 状态为运行中
		if r.ExecutionDAO != nil {
			r.syncTaskStatusToMySQL(ctx, &task)
		}
	} else {
		// 非首次创建，同步状态到 MySQL（处理状态变更）
		if r.ExecutionDAO != nil {
			r.syncTaskStatusToMySQL(ctx, &task)
		}
	}
	return ctrl.Result{}, nil
}

func (r *ProbeTaskReconciler) deleteAllRelateResource(ctx context.Context, task *kubeproberv1.ProbeTask) error {
	if r.ProxyConfig == nil || r.ProxyConfig.ProxyHost == "" {
		klog.Errorf("ProxyConfig is not set, cannot delete resources")
		return fmt.Errorf("ProxyConfig is not set")
	}

	// 遍历巡检任务需要的集群
	for _, clusterName := range task.Spec.Cluster {
		var cluster kubeproberv1.Cluster
		if err := r.Get(ctx, types.NamespacedName{Namespace: r.Namespace, Name: clusterName}, &cluster); err != nil {
			klog.Errorf("delete Cluster(%s) relate resource fail: %v", clusterName, err)
			continue
		}

		// 使用代理服务从 Agent 删除 ProbeReport
		clusterCode := clusterName // TODO: 如果需要，可以从 Cluster CRD 的某个字段或通过 /basicapp/cluster 接口获取映射
		reportNamespace := cluster.Spec.ClusterConfig.ProbeNamespaces

		if err := proxyclient.DeleteProbeReportFromAgent(
			r.ProxyConfig,
			clusterCode,
			task.Name,
			reportNamespace,
		); err != nil {
			klog.Errorf("delete Cluster(%s) ProbeReport fail: %v", clusterName, err)
			continue
		}

		// Probe, ProbeStatus, Job, Pod 等相关资源通过Owner关系，自动级联删除
	}
	return nil
}

func (r *ProbeTaskReconciler) CancelProbe(ctx context.Context, task *kubeproberv1.ProbeTask) error {
	if r.ProxyConfig == nil || r.ProxyConfig.ProxyHost == "" {
		klog.Errorf("ProxyConfig is not set, cannot cancel probes")
		return fmt.Errorf("ProxyConfig is not set")
	}

	for _, clusterName := range task.Spec.Cluster {
		var cluster kubeproberv1.Cluster
		if err := r.Get(ctx, types.NamespacedName{Namespace: r.Namespace, Name: clusterName}, &cluster); err != nil {
			return err
		}

		// 使用代理服务从 Agent 删除 Probe
		clusterCode := clusterName // TODO: 如果需要，可以从 Cluster CRD 的某个字段或通过 /basicapp/cluster 接口获取映射
		probeNamespace := cluster.Spec.ClusterConfig.ProbeNamespaces

		for _, probe := range task.Spec.Probes {
			probeName := fmt.Sprintf("%s-%s", probe.Name, task.Name)
			if err := proxyclient.DeleteProbeFromAgent(
				r.ProxyConfig,
				clusterCode,
				probeName,
				probeNamespace,
			); err != nil {
				klog.Errorf("Failed to delete Probe %s/%s in cluster %s: %v", probeNamespace, probeName, clusterName, err)
			}
		}

		// ProbeStatus, Job, Pod 等相关资源通过Owner关系，自动级联删除
		// ProbReport 根据过期策略，执行定时删除操作。
	}
	return nil
}

func (r *ProbeTaskReconciler) CreateProbeAndReport(ctx context.Context, task *kubeproberv1.ProbeTask) error {
	if r.ProxyConfig == nil || r.ProxyConfig.ProxyHost == "" {
		return fmt.Errorf("ProxyConfig is not set, cannot create probes and reports")
	}

	errInfo := make(map[string]kubeproberv1.ClusterProbeError)
	clustersMap := map[string]*kubeproberv1.Cluster{}
	clusterNames := task.Spec.Cluster
	if len(clusterNames) > 0 && clusterNames[0] == "*" {
		op := &client.ListOptions{}
		if str, ok := task.Labels["cluster/level"]; ok {
			levels := strings.Split("_", str)
			level := strings.Join(levels, ",")
			se, err := labels.Parse(fmt.Sprintf("cluster/level in (%s)", level))
			if err != nil {
				klog.Error(err)
			} else {
				op.LabelSelector = se
			}
		}
		var list kubeproberv1.ClusterList
		if err := r.List(ctx, &list, op); err != nil {
			errInfo["*"] = kubeproberv1.ClusterProbeError{ClusterErr: fmt.Sprintf("get Cluster(%s) resource fail, %v", "*", err), ProbeErr: map[string]string{}}
		}
		clusterNameList := make([]string, 0, len(list.Items))
		for _, item := range list.Items {
			clusterNameList = append(clusterNameList, item.Name)
		}
		clusterNames = clusterNameList
	}
	// 登记追踪任务结果
	r.ProbeTaskResult[task.Name] = make(kubeproberv1.ClusterProbeComplete)
	for _, cluster := range clusterNames {
		com := make(kubeproberv1.ProbeComplete)
		for _, probe := range task.Spec.Probes {
			com[probe.Name] = false
		}
		r.ProbeTaskResult[task.Name][cluster] = com
	}
	for _, clusterName := range clusterNames {
		// 获取所有需要巡检的集群
		var cluster kubeproberv1.Cluster
		if err := r.Get(ctx, types.NamespacedName{Namespace: r.Namespace, Name: clusterName}, &cluster); err != nil {
			errInfo[clusterName] = kubeproberv1.ClusterProbeError{ClusterErr: fmt.Sprintf("get Cluster(%s) resource fail, %v", clusterName, err), ProbeErr: map[string]string{}}
			clustersMap[clusterName] = nil
			r.Recorder.Event(task, "Warning", "Create", errInfo[clusterName].ClusterErr)
			continue
		}
		errInfo[clusterName] = kubeproberv1.ClusterProbeError{ProbeErr: map[string]string{}}
		clustersMap[clusterName] = &cluster
	}
	// 生成本次需要执行的巡检项模板
	var probes []kubeproberv1.Probe
	for _, probeMeta := range task.Spec.Probes {
		var temp kubeproberv1.Probe
		if err := r.Get(ctx, types.NamespacedName{Namespace: r.Namespace, Name: probeMeta.Name}, &temp); err != nil {
			for _, clusterName := range task.Spec.Cluster {
				errInfo[clusterName].ProbeErr[probeMeta.Name] = fmt.Sprintf("get Probe(%s) resource fail, %v", probeMeta.Name, err)
			}
			continue
		}
		probe := kubeproberv1.Probe{
			TypeMeta: metav1.TypeMeta{
				Kind:       "Probe",
				APIVersion: "kubeprober.erda.cloud/v1",
			},
			Spec: temp.Spec,
			ObjectMeta: metav1.ObjectMeta{
				Name:   temp.Name,
				Labels: map[string]string{"probe": temp.Name},
			},
		}
		probe.Spec.Template.Containers[0].Args = probeMeta.Args
		probes = append(probes, probe)
	}
	// 生成巡检报告模板
	reportTemplate := kubeproberv1.ProbeReport{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ProbeReport",
			APIVersion: "kubeprober.erda.cloud/v1",
		},
		Spec: kubeproberv1.ProbeReportSpec{
			Description: task.Spec.Description,
			Probes:      task.Spec.Probes,
			Result:      kubeproberv1.ProbeReportResult{},
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:   fmt.Sprintf("%s", task.Name),
			Labels: map[string]string{"TaskRecord": task.Name},
		},
		Status: kubeproberv1.ProbeReportStatus{},
	}
	// 遍历创建
	bol1, bol2 := true, true
	for clusterName, cluster := range clustersMap {
		if cluster == nil {
			continue
		}
		report := reportTemplate.DeepCopy()
		klog.V(1).Infoln(report.TypeMeta, reportTemplate.TypeMeta)
		report.TypeMeta = reportTemplate.TypeMeta
		report.Spec.Cluster = clusterName
		ns := cluster.Spec.ClusterConfig.ProbeNamespaces
		report.Namespace = ns

		// 使用代理服务在 Agent 创建 ProbeReport
		clusterCode := clusterName // TODO: 如果需要，可以从 Cluster CRD 的某个字段或通过 /basicapp/cluster 接口获取映射
		if err := proxyclient.CreateProbeReportInAgent(r.ProxyConfig, clusterCode, report); err != nil {
			if entry, ok := errInfo[clusterName]; ok {
				entry.ClusterErr = fmt.Sprintf("create report %s/%s fail ,node cluster: %s, err: %v", ns, report.Name, clusterName, err)
				errInfo[clusterName] = entry
				r.Recorder.Event(task, "Warning", "Create", entry.ClusterErr)
			}
			continue
		}

		// 判断是否生成成功，获取UID
		report1, err := proxyclient.GetProbeReportFromAgent(r.ProxyConfig, clusterCode, report.Name, ns)
		if err != nil || report1 == nil {
			if entry, ok := errInfo[clusterName]; ok {
				entry.ClusterErr = fmt.Sprintf("get report %s/%s fail ,node cluster: %s, err: %v", ns, report.Name, clusterName, err)
				errInfo[clusterName] = entry
			}
			continue
		}
		klog.V(1).Infoln(report1.Kind, report1.APIVersion, report1.Name, report1.UID)

		// 创建巡检探针
		for _, template := range probes {
			probe := template.DeepCopy()
			probe.Name = fmt.Sprintf("%s-%s", template.Name, report.Name)
			probe.Namespace = ns
			// 建立父子关系
			probe.OwnerReferences = []metav1.OwnerReference{{
				APIVersion:         kubeproberv1.GroupVersion.String(),
				Kind:               "ProbeReport",
				Name:               report1.Name,
				UID:                report1.UID,
				Controller:         &bol1,
				BlockOwnerDeletion: &bol2,
			}}
			if err := proxyclient.CreateProbeInAgent(r.ProxyConfig, clusterCode, probe, ns); err != nil {
				errInfo[clusterName].ProbeErr[probe.Name] = fmt.Sprintf("create probe-once %s/%s fail ,node cluster: %s, err: %v", ns, report.Name, clusterName, err)
				continue
			}
		}
	}
	// 更新错误信息
	if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		task.Status.Error = errInfo
		if _, exist := r.ProbeTaskResult[task.Name]; exist {
			task.Status.ClusterComplete = r.ProbeTaskResult[task.Name].DeepCopy()
			task.Status.Error = errInfo
		}
		return r.Status().Update(ctx, task)
	}); err != nil {
		klog.Errorf("Update ProbeTask(%s:%s) Status to %s fail, %v", task.Namespace, task.Name, errInfo, err)
	}

	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ProbeTaskReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubeproberv1.ProbeTask{}).WithEventFilter(&ProbeTaskPredicate{}).
		Complete(r)
}

// StartProbeTaskResultMonitor monitor ProbeTask result and set Status.State to FINISH or TIMEOUT
func (r *ProbeTaskReconciler) StartProbeTaskResultMonitor(probeTaskStatusCh chan apistructs.ProbeFinishReq) {
	go func() {
		ctx := context.Background()
		tic := time.Tick(30 * time.Second)
		for {
			select {
			// according to agent-cluster report, modify ProbeTaskResult
			case req := <-probeTaskStatusCh:
				if m1, exist := r.ProbeTaskResult[req.TaskName]; exist {
					if m2, exist := m1[req.ClusterName]; exist {
						if _, exist := m2[req.ProbeName]; exist {
							m2[req.ProbeName] = true
						} else {
							klog.Errorf("ProbeTask(%s) Cluster(%s) Probe(%s) not exist in ProbeMap", req.TaskName, req.ClusterName, req.ProbeName)
						}
					} else {
						klog.Errorf("ProbeTask(%s) Cluster(%s) Probe(%s) not exist in ClusterMap", req.TaskName, req.ClusterName, req.ProbeName)
					}
				} else {
					klog.Errorf("ProbeTask(%s) Cluster(%s) Probe(%s) not exist in ProbeTaskMap", req.TaskName, req.ClusterName, req.ProbeName)
				}
			case <-tic:
				taskList := &kubeproberv1.ProbeTaskList{}
				err := r.List(ctx, taskList)
				if err != nil {
					klog.Errorf("List ProbeTask fail, %v", err)
					continue
				}
				m := make(map[string]struct{})
				for _, task := range taskList.Items {
					m[task.Name] = struct{}{}
					// 只对非终态的 ProbeTask 判定是否需要修改为 FINISH/TIMEOUT
					if task.Status.State != kubeproberv1.STATE_FINISH && task.Status.State != kubeproberv1.STATE_TIMEOUT && task.Status.State != kubeproberv1.STATE_FAILURE {
						// FINISH
						if r.updateStateToFinish(ctx, task) {
							continue
						}
						// TIMEOUT
						r.updateStateToTimeout(ctx, task)
					} else if r.ExecutionDAO != nil {
						// 对于已完成的任务，定期同步结果（确保结果被持久化）
						if task.Status.State == kubeproberv1.STATE_FINISH || task.Status.State == kubeproberv1.STATE_TIMEOUT {
							go r.syncProbeReportResults(ctx, &task)
						}
					}
				}
				// 清理失效的KEY
				for task := range r.ProbeTaskResult {
					if _, exist := m[task]; !exist {
						delete(r.ProbeTaskResult, task)
					}
				}
			}
		}
	}()
}

func (r *ProbeTaskReconciler) updateStateToFinish(ctx context.Context, task kubeproberv1.ProbeTask) bool {
	if _, exist := r.ProbeTaskResult[task.Name]; exist {
		allComplete := true
		for clusterName, cc := range r.ProbeTaskResult[task.Name] {
			// 如果ProbeTask创建时，存在cluster错误，则跳过检查
			if task.Status.Error[clusterName].ClusterErr != "" {
				continue
			}
			for probeName, pc := range cc {
				// 如果ProbeTask创建时，存在probe错误，则跳过检查
				if task.Status.Error[clusterName].ProbeErr[probeName] != "" {
					continue
				}
				if pc == false {
					allComplete = false
					break
				}
			}
		}
		if allComplete {
			// 更新状态
			return r.updateState(ctx, task, kubeproberv1.STATE_FINISH)
		}
	} else {
		if task.Status.State == kubeproberv1.STATE_RUNNING {
			klog.Errorf("ProbeTask(%s:%s) not exist in ProbeTaskMap", task.Namespace, task.Name)
		}
	}
	return false
}

func (r *ProbeTaskReconciler) updateStateToTimeout(ctx context.Context, task kubeproberv1.ProbeTask) bool {
	// 此处不使用 task.Status.StartTime ，可能任务下发完其他agent-cluster需要些时间，此时这个值为空
	if time.Now().After(task.CreationTimestamp.Add(task.Spec.Timeout.Duration)) {
		if task.Status.State == kubeproberv1.STATE_RUNNING {
			// 移除agent-cluster中Probe资源
			if r.EnableProbeTaskTimeout {
				if err := r.CancelProbe(ctx, &task); err != nil {
					klog.Errorf("ProbeTask(%s:%s) Delete agent-cluster Probe fail, %v", task.Namespace, task.Name, err)
				}
				klog.V(1).Infof("ProbeTask(%s:%s) Delete agent-cluster Probe success", task.Namespace, task.Name)
			} else {
				klog.V(1).Infof("ProbeTask(%s:%s) don't delete agent-cluster Probe although TIMEOUT because flag forbid", task.Namespace, task.Name)
			}
			// 更新状态
			return r.updateState(ctx, task, kubeproberv1.STATE_TIMEOUT)
		} else {
			klog.Errorf("ProbeTask(%s:%s) is timeout but current state is %s (not RUNNING)", task.Namespace, task.Name, task.Status.State)
		}
	}
	return false
}

func (r *ProbeTaskReconciler) updateState(ctx context.Context, task kubeproberv1.ProbeTask, state string) bool {
	if err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		task.Status.State = state
		t := metav1.Now()
		task.Status.EndTime = &t
		if _, exist := r.ProbeTaskResult[task.Name]; exist {
			task.Status.ClusterComplete = r.ProbeTaskResult[task.Name].DeepCopy()
		}
		return r.Status().Update(ctx, &task)
	}); err != nil {
		klog.Errorf("Update ProbeTask(%s:%s) Status to %s fail, %v", task.Namespace, task.Name, state, err)
	} else {
		klog.V(1).Infof("Update ProbeTask(%s:%s) to %s", task.Namespace, task.Name, state)

		// 同步状态到 MySQL
		if r.ExecutionDAO != nil {
			r.syncTaskStatusToMySQL(ctx, &task)

			// 如果任务完成（FINISH/TIMEOUT），同步 ProbeReport 结果
			if state == kubeproberv1.STATE_FINISH || state == kubeproberv1.STATE_TIMEOUT {
				go r.syncProbeReportResults(ctx, &task)
			}
		}

		// 移除跟踪
		if _, exist := r.ProbeTaskResult[task.Name]; exist {
			delete(r.ProbeTaskResult, task.Name)
		}
		return true
	}
	return false
}

// syncTaskStatusToMySQL 同步任务状态到 MySQL
func (r *ProbeTaskReconciler) syncTaskStatusToMySQL(ctx context.Context, task *kubeproberv1.ProbeTask) {
	if r.ExecutionDAO == nil {
		return
	}

	executionRecordName := converter.GenerateExecutionRecordName(task.Name, task.CreationTimestamp.Time)
	record := converter.ConvertProbeTaskToExecutionRecord(task, executionRecordName)

	// 尝试更新，如果不存在则创建
	if err := r.ExecutionDAO.UpdateExecutionRecord(record); err != nil {
		// 如果更新失败（记录不存在），则创建
		if err := r.ExecutionDAO.CreateExecutionRecord(record); err != nil {
			klog.Errorf("Failed to sync task status to MySQL, task=%s err=%v", task.Name, err)
		} else {
			klog.V(2).Infof("Created execution record in MySQL: %s (state=%s)", executionRecordName, task.Status.State)
		}
	} else {
		klog.V(2).Infof("Updated execution record in MySQL: %s (state=%s)", executionRecordName, task.Status.State)
	}
}

// syncProbeReportResults 从各个集群获取 ProbeReport 并同步到 MySQL
func (r *ProbeTaskReconciler) syncProbeReportResults(ctx context.Context, task *kubeproberv1.ProbeTask) {
	if r.ExecutionDAO == nil {
		return
	}

	var reports []*kubeproberv1.ProbeReport
	clusterNames := task.Spec.Cluster

	// 处理 "*" 通配符，获取所有集群
	if len(clusterNames) > 0 && clusterNames[0] == "*" {
		op := &client.ListOptions{}
		if str, ok := task.Labels["cluster/level"]; ok {
			levels := strings.Split(str, "_")
			level := strings.Join(levels, ",")
			se, err := labels.Parse(fmt.Sprintf("cluster/level in (%s)", level))
			if err != nil {
				klog.Error(err)
			} else {
				op.LabelSelector = se
			}
		}
		var list kubeproberv1.ClusterList
		if err := r.List(ctx, &list, op); err != nil {
			klog.Errorf("Failed to list clusters for syncing results: %v", err)
			return
		}
		clusterNames = make([]string, 0, len(list.Items))
		for _, item := range list.Items {
			clusterNames = append(clusterNames, item.Name)
		}
	}

	// 遍历所有集群，获取 ProbeReport
	for _, clusterName := range clusterNames {
		var cluster kubeproberv1.Cluster
		if err := r.Get(ctx, types.NamespacedName{Namespace: r.Namespace, Name: clusterName}, &cluster); err != nil {
			klog.V(2).Infof("Failed to get cluster %s for syncing results: %v", clusterName, err)
			continue
		}

		var report *kubeproberv1.ProbeReport
		var err error
		reportName := task.Name
		reportNamespace := cluster.Spec.ClusterConfig.ProbeNamespaces

		// 使用代理服务从 Agent 获取 ProbeReport
		if r.ProxyConfig == nil || r.ProxyConfig.ProxyHost == "" {
			klog.Errorf("ProxyConfig is not set, cannot get ProbeReport from cluster %s", clusterName)
			continue
		}

		// 注意：这里使用 clusterName 作为 clusterCode，如果需要映射关系，需要从 /basicapp/cluster 接口获取
		clusterCode := clusterName // TODO: 如果需要，可以从 Cluster CRD 的某个字段或通过 /basicapp/cluster 接口获取映射

		report, err = proxyclient.GetProbeReportFromAgent(
			r.ProxyConfig,
			clusterCode,
			reportName,
			reportNamespace,
		)
		if err != nil {
			klog.V(2).Infof("Failed to get ProbeReport from agent for cluster %s (code: %s): %v", clusterName, clusterCode, err)
			continue
		}
		if report == nil {
			klog.V(2).Infof("ProbeReport %s/%s not found in cluster %s", reportNamespace, reportName, clusterName)
			continue
		}

		report.Spec.Cluster = clusterName
		reports = append(reports, report)
	}

	// 同步结果到 MySQL
	if len(reports) > 0 {
		r.syncProbeReportResultsToMySQL(ctx, task, reports)
	} else {
		klog.V(2).Infof("No ProbeReport found for task %s, skip syncing to MySQL", task.Name)
	}
}

// syncProbeReportResultsToMySQL 同步 ProbeReport 结果到 MySQL item 详情表
func (r *ProbeTaskReconciler) syncProbeReportResultsToMySQL(ctx context.Context, task *kubeproberv1.ProbeTask, reports []*kubeproberv1.ProbeReport) {
	if r.ExecutionDAO == nil {
		return
	}

	executionRecordName := converter.GenerateExecutionRecordName(task.Name, task.CreationTimestamp.Time)
	taskTemplateUUID := string(task.UID)

	var allDetails []*models.ProbeItemExecutionDetail
	var totalItems, warningItems, errorItems int
	var successRate float64

	// 收集所有 item 详情
	for _, report := range reports {
		clusterCode := report.Spec.Cluster
		details := converter.ConvertProbeReportToItemDetails(taskTemplateUUID, executionRecordName, clusterCode, report)
		allDetails = append(allDetails, details...)

		// 统计该 report 的 items
		for _, checker := range report.Status.Checkers {
			totalItems++
			switch checker.Status {
			case kubeproberv1.CheckerStatusWARN:
				warningItems++
			case kubeproberv1.CheckerStatusError:
				errorItems++
			}
		}
	}

	// 批量写入 item 详情
	if len(allDetails) > 0 {
		if err := r.ExecutionDAO.BatchCreateItemDetails(allDetails); err != nil {
			klog.Errorf("Failed to sync probe report results to MySQL, task=%s err=%v", task.Name, err)
			return
		}
		klog.V(2).Infof("Synced %d item details to MySQL for task %s", len(allDetails), task.Name)
	}

	// 更新执行记录的统计信息
	if totalItems > 0 {
		passItems := totalItems - errorItems
		successRate = float64(passItems) / float64(totalItems) * 100

		record, err := r.ExecutionDAO.GetExecutionRecord(taskTemplateUUID, executionRecordName)
		if err == nil {
			record.ItemNum = totalItems
			record.WarningItemNum = warningItems
			record.ErrorItemNum = errorItems
			record.SuccessRate = successRate
			if err := r.ExecutionDAO.UpdateExecutionRecord(record); err != nil {
				klog.Errorf("Failed to update execution record statistics, task=%s err=%v", task.Name, err)
			} else {
				klog.V(2).Infof("Updated execution record statistics for task %s: total=%d, warning=%d, error=%d, success_rate=%.2f%%",
					task.Name, totalItems, warningItems, errorItems, successRate)
			}
		} else {
			klog.V(2).Infof("Execution record not found for task %s, will be created on next sync", task.Name)
		}
	}
}

type ProbeTaskPredicate struct {
	predicate.Funcs
}

func (rl *ProbeTaskPredicate) Update(e event.UpdateEvent) bool {
	return true
}

func (rl *ProbeTaskPredicate) Create(e event.CreateEvent) bool {
	return true
}

func (rl *ProbeTaskPredicate) Delete(e event.DeleteEvent) bool {
	return true
}

func (rl *ProbeTaskPredicate) Generic(e event.GenericEvent) bool {
	klog.Errorf("generic generic\n")
	return true
}
