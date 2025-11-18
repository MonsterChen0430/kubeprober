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

package controllers

import (
	"bytes"
	"context"
	"fmt"
	"gitlab.myhexin.com/k8s/kubeprober/apistructs"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-agent/options"
	"io/ioutil"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/json"
	"k8s.io/klog"
	"net/http"
	"strings"
	"time"

	"github.com/go-logr/logr"
	"github.com/google/go-cmp/cmp"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	logger "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

const probeFinishSuffix = "/finish"

// ProbeStatusReconciler reconciles a ProbeStatus object
type ProbeStatusReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	log    logr.Logger
}

func (r *ProbeStatusReconciler) initLogger(ctx context.Context) {
	r.log = logger.FromContext(ctx)
}

//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=probestatuses,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=probestatuses/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=probestatuses/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the ProbeStatus object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.8.3/pkg/reconcile
func (r *ProbeStatusReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	r.initLogger(ctx)
	var err error
	r.log.V(1).Info("????")

	pod := corev1.Pod{}
	err = r.Get(ctx, req.NamespacedName, &pod)
	if err != nil {
		if apierrors.IsNotFound(err) {
			//r.log.V(1).Info("could not found probe pod")
			return ctrl.Result{}, nil
		} else {
			r.log.V(1).Error(err, "could not get probe pod")
			return ctrl.Result{}, err
		}
	}

	err = probeLabelsCheck(pod.Labels)
	if err != nil {
		r.log.V(1).Error(err, "probe labels check failed", "labels", pod.Labels)
		return ctrl.Result{}, err
	}

	if len(pod.Status.ContainerStatuses) > 0 {
		containerStatus := pod.Status.ContainerStatuses[0]
		if !containerStatus.Ready {
			r.log.V(1).Info("pod is not ready", "pod status", containerStatus.State.String())
		}
	}
	if pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
		// 通知master 该探针任务完成
		triggerFinish(r.Client, types.NamespacedName{Name: pod.Labels[kubeproberv1.LabelKeyProbeName], Namespace: pod.Labels[kubeproberv1.LabelKeyProbeNameSpace]})

		// 更新状态
		statusPatch := kubeproberv1.ProbeStatus{
			Status: kubeproberv1.ProbeStatusStates{
				Finished: true,
			},
		}
		var patch []byte
		if patch, err = json.Marshal(statusPatch); err != nil {
			return ctrl.Result{}, err
		}
		if err = r.Status().Patch(ctx, &kubeproberv1.ProbeStatus{
			ObjectMeta: metav1.ObjectMeta{
				Name:      pod.Labels[kubeproberv1.LabelKeyProbeName],
				Namespace: pod.Labels[kubeproberv1.LabelKeyProbeNameSpace],
			},
		}, client.RawPatch(types.MergePatchType, patch)); err != nil {
			r.log.V(1).Error(err, "update probestatus status error", "probestatus", pod.Labels[kubeproberv1.LabelKeyProbeName])
			return ctrl.Result{}, err
		}
		logger.Log.V(1).Info("update probe status finish field successfully", "content", r)
	}

	return ctrl.Result{}, nil
}

func triggerFinish(cli client.Client, probe types.NamespacedName) {
	var err error
	// 获取 ProbeTask 和 Probe 的 name
	probeObj := &kubeproberv1.Probe{}
	if err = cli.Get(context.Background(), probe, probeObj); err != nil {
		klog.Error(fmt.Sprintf("get Probe fail"))
		return
	}
	probeOriginName := probeObj.Labels["probe"]
	taskName := strings.TrimPrefix(probeObj.Name, probeOriginName+"-")
	// 向master上报当前集群 巡检完成
	var rsp *http.Response
	collectorEndpoint := options.ProbeAgentConf.ProbeMasterAddr + probeFinishSuffix
	r := apistructs.ProbeFinishReq{
		TaskName:    taskName,
		ClusterName: options.ProbeAgentConf.ClusterName,
		ProbeName:   probeOriginName,
	}
	data, err := json.Marshal(r)
	if err != nil {
		logger.Log.Error(err, "json.Marshal failed")
		return
	}
	if rsp, err = http.Post(collectorEndpoint, "application/json", bytes.NewBuffer(data)); err != nil {
		logger.Log.Error(err, "send probe status to probe-master failed")
		return
	}
	body, _ := ioutil.ReadAll(rsp.Body)
	if rsp.StatusCode != http.StatusOK {
		logger.Log.Error(err, string(body))
	}
	rsp.Body.Close()
}

func FilterFailedStatus(p corev1.PodStatus, labels map[string]string) (failed bool, status kubeproberv1.ProbeCheckerStatus) {
	if p.Phase == corev1.PodRunning || p.Phase == corev1.PodSucceeded {
		return
	}
	if p.Phase == corev1.PodPending && len(p.Conditions) != 0 {
		for _, c := range p.Conditions {
			if c.Type == corev1.PodScheduled && c.Status == corev1.ConditionFalse {
				failed = true
				pName := labels[kubeproberv1.LabelKeyProbeName]
				status = genProbeCheckerStatus(c.Reason, c.Message, pName)
				return
			}
		}
	}
	if p.Phase == corev1.PodFailed && p.Reason != "" {
		failed = true
		pName := labels[kubeproberv1.LabelKeyProbeName]
		status = genProbeCheckerStatus(p.Reason, p.Message, pName)
		return
	}
	return
}

func genProbeCheckerStatus(reason, msg, pName string) (status kubeproberv1.ProbeCheckerStatus) {
	now := metav1.Now()
	status = kubeproberv1.ProbeCheckerStatus{
		Name:    pName,
		Status:  kubeproberv1.CheckerStatusUNKNOWN,
		Message: fmt.Sprintf("pod running failed, reason: %s, message: %s", reason, msg),
		LastRun: &now,
	}
	return
}

func probeLabelsCheck(labels map[string]string) (err error) {
	if len(labels) == 0 {
		err = fmt.Errorf("empty labels")
		return
	}
	pNamespace := labels[kubeproberv1.LabelKeyProbeNameSpace]
	pName := labels[kubeproberv1.LabelKeyProbeName]
	if pNamespace == "" || pName == "" {
		err = fmt.Errorf("invalid probe label info, some is empty, probeNamespace:%s, probeName:%s", pNamespace, pName)
		return
	}
	return
}

func ReportProbeResult(c client.Client, r kubeproberv1.ReportProbeStatusSpec) error {
	ctx := context.Background()
	ps := kubeproberv1.ProbeStatus{}
	key := client.ObjectKey{Namespace: r.ProbeNamespace, Name: r.ProbeName}
	err := c.Get(ctx, key, &ps)
	if err != nil {
		if apierrors.IsNotFound(err) {
			ps := newProbeStatus(r)
			// 关联 Probe
			pr := &kubeproberv1.Probe{}
			if err := c.Get(ctx, client.ObjectKey{Namespace: r.ProbeNamespace, Name: r.ProbeName}, pr); err != nil {
				logger.Log.V(1).Error(err, "get probe report fail")
				return err
			}
			ps.OwnerReferences = append(ps.OwnerReferences, metav1.OwnerReference{
				APIVersion: pr.APIVersion,
				Kind:       pr.Kind,
				Name:       pr.Name,
				UID:        pr.UID,
			})
			// 创建 ProbeStatus
			err := c.Create(ctx, &ps)
			if err != nil {
				logger.Log.V(1).Error(err, "create probe status failed", "content", r)
				return err
			} else {
				logger.Log.V(1).Info("create probe status successfully", "content", r)
				return nil
			}
		} else {
			logger.Log.V(1).Error(err, "get probe status failed", "content", r)
			return err
		}
	}

	needUpdate, ups := mergeProbeStatus(r, ps)
	logger.Log.V(2).Info("status merge info", "incoming probe status", r, "need update", needUpdate, "before merge", ps, "after merge", ups)
	// TODO: optimize using patch method
	if needUpdate {
		err = c.Update(ctx, &ups)
		if err != nil {
			logger.Log.V(1).Error(err, "update probe status failed", "content", r)
			return err
		}
		logger.Log.V(1).Info("update probe status successfully", "content", r)
	} else {
		logger.Log.V(1).Info("ignore duplicate status report", "content", r)
	}
	return nil
}

// probe status not exist, create it based on the incoming one probe item status
func newProbeStatus(r kubeproberv1.ReportProbeStatusSpec) (s kubeproberv1.ProbeStatus) {
	s = kubeproberv1.ProbeStatus{
		ObjectMeta: metav1.ObjectMeta{
			Name:      r.ProbeName,
			Namespace: r.ProbeNamespace,
			Labels: map[string]string{
				kubeproberv1.ProbeReportName: r.ReportName,
			},
		},
		Spec: kubeproberv1.ProbeStatusSpec{
			Checkers: r.Checkers,
		},
	}
	return
}

func mergeProbeStatus(r kubeproberv1.ReportProbeStatusSpec, s kubeproberv1.ProbeStatus) (bool, kubeproberv1.ProbeStatus) {

	var existCheckerList []string
	// check whether need to update probe status
	update := true
	for _, i := range s.Spec.Checkers {
		existCheckerList = append(existCheckerList, i.Name)
	}
	for _, i := range r.Checkers {
		index, flag := IsContain(existCheckerList, i.Name)
		if flag {
			s.Spec.Checkers[index].Status = i.Status
			s.Spec.Checkers[index].Message = i.Message
			s.Spec.Checkers[index].LastRun = i.LastRun
			s.Spec.Checkers[index].Advice = i.Advice
			s.Spec.Checkers[index].ProbeName = i.ProbeName
		} else {
			s.Spec.Checkers = append(s.Spec.Checkers, i)
		}

	}
	return update, s
}

// needUpdate: prevent frequently update
func needUpdate(new, old kubeproberv1.ProbeCheckerStatus) bool {
	// TODO: check interval could change depend on runInterval
	if new.Status == old.Status && new.Message == old.Message && (new.LastRun.Sub(old.LastRun.Time) < 2*time.Minute) {
		return false
	}
	return true
}

//PodPredicates filter exception pod
type PodPredicates struct {
	predicate.Funcs
}

//ProbeStatusPredicates filter probestatus
type ProbeStatusPredicates struct {
	predicate.Funcs
}

func (p *PodPredicates) Create(e event.CreateEvent) bool {
	// TODO: when controller start, create event generated for exist crd resource; should ignore finished probe job, maybe status field needed
	n := getNamespaceName(e.Object)
	logger.Log.V(2).Info("ignore create event for probe pod", "pod", n)
	return false
}

func (p *PodPredicates) Delete(e event.DeleteEvent) bool {
	n := getNamespaceName(e.Object)
	logger.Log.V(2).Info("ignore delete event for probe pod", "pod", n)
	return false
}

func (p *PodPredicates) Update(e event.UpdateEvent) bool {
	n := getNamespaceName(e.ObjectNew)
	oldObject := e.ObjectOld.(*corev1.Pod)
	newObject := e.ObjectNew.(*corev1.Pod)

	if probeLabelsCheck(newObject.Labels) != nil {
		return false
	}

	if cmp.Equal(oldObject.Status, newObject.Status) {
		return false
	}
	logger.Log.V(1).Info("update event for probe pod, status change", "pod", n, "status new", newObject.Status, "status old", oldObject.Status)
	return true
}

func (p *PodPredicates) Generic(e event.GenericEvent) bool {
	n := getNamespaceName(e.Object)
	logger.Log.V(2).Info("generic event for probe pod", "pod", n)
	return true
}

// SetupWithManager sets up the controller with the Manager.
func (r *ProbeStatusReconciler) SetupWithManager(mgr ctrl.Manager) error {
	podPredicates := builder.WithPredicates(&PodPredicates{})
	return ctrl.NewControllerManagedBy(mgr).
		//watch pod, get failed probe pod and update related probe status
		For(&corev1.Pod{}, podPredicates).
		// watch probe status but do nothing, only cache & sync probe status
		Complete(r)
}

func IsContain(items []string, item string) (int, bool) {
	for index, eachItem := range items {
		if eachItem == item {
			return index, true
		}
	}
	return 0, false
}
