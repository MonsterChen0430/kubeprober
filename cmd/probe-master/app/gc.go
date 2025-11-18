package app

import (
	"context"
	"encoding/base64"
	"fmt"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	dialclient "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/tunnel-client"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/klog"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"strings"
	"time"
)

//Generate k8sclient of cluster
func generateClient(config *rest.Config) (client.Client, error) {
	var err error
	var c client.Client

	c, err = client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		return nil, err
	}
	return c, nil
}

//Generate k8sclient of cluster
func generateProbeClient(cluster *kubeproberv1.Cluster) (client.Client, error) {
	var clusterToken []byte
	var err error
	var c client.Client
	var config *rest.Config

	if cluster.Spec.ClusterConfig.Token != "" {
		if clusterToken, err = base64.StdEncoding.DecodeString(cluster.Spec.ClusterConfig.Token); err != nil {
			klog.Errorf("token, %+v\n", err)
			return nil, err
		}
		config, err = dialclient.GetDialerRestConfig(cluster.Name, &dialclient.ManageConfig{
			Type:    dialclient.ManageProxy,
			Address: cluster.Spec.ClusterConfig.Address,
			Token:   strings.Trim(string(clusterToken), "\n"),
		})
		if err != nil {
			return nil, err
		}
	} else {
		config, err = dialclient.GetDialerRestConfig(cluster.Name, &dialclient.ManageConfig{
			Type:     dialclient.ManageProxy,
			Address:  cluster.Spec.ClusterConfig.Address,
			CertData: cluster.Spec.ClusterConfig.CertData,
			KeyData:  cluster.Spec.ClusterConfig.KeyData,
		})
		if err != nil {
			return nil, err
		}
	}
	scheme := runtime.NewScheme()
	kubeproberv1.AddToScheme(scheme)
	clientgoscheme.AddToScheme(scheme)

	c, err = client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		return nil, err
	}
	return c, nil
}

func gcProbeReport(period, namespace string, conf *rest.Config) {
	defer func() {
		if err := recover(); err != nil {
			klog.Errorf("recover gcProbeReport from err:%v", err)
			go gcProbeReport(period, namespace, conf)
		}
	}()
	p, err := time.ParseDuration(period)
	if err != nil {
		klog.Errorf("parse %s to time.Duration fail, err:%v", period, err)
		return
	}

	agentClients := make(map[string]client.Client)
	clusters := make(map[string]kubeproberv1.Cluster)
	masterClient, err := generateClient(conf)
	if err != nil {
		klog.Errorf("get k8s client fail, err:%v", err)
		return
	}

	for {
		time.Sleep(24 * time.Hour)
		klog.V(1).Info("Begin to GC ProbeReport")

		ctx := context.Background()
		taskList := &kubeproberv1.ProbeTaskList{}
		err = masterClient.List(ctx, taskList, &client.ListOptions{Namespace: namespace})
		if err != nil {
			klog.Errorf("List ProbeTask fail, err:%v", err)
			return
		}
		for _, task := range taskList.Items {
			// 如果任务没有超时，不清理
			if time.Since(task.CreationTimestamp.Time) < p {
				continue
			}
			// 清理agent集群中的ProbeReport
			for _, clusterName := range task.Spec.Cluster {
				if _, exist := agentClients[clusterName]; !exist {
					var cluster kubeproberv1.Cluster
					if err := masterClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: clusterName}, &cluster); err != nil {
						klog.Errorf("query Cluster(%s) fail: %v", clusterName, err)
						continue
					}
					// 获取客户端
					c, err := generateProbeClient(&cluster)
					if err != nil {
						klog.Errorf("get Cluster(%s) client fail: %v", clusterName, err)
						continue
					}
					agentClients[clusterName] = c
					clusters[clusterName] = cluster
				}

				// 删除 ProbeReport
				if err := agentClients[clusterName].Delete(ctx, &kubeproberv1.ProbeReport{
					ObjectMeta: metav1.ObjectMeta{
						Name:      task.Name,
						Namespace: clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces,
					},
					TypeMeta: metav1.TypeMeta{
						Kind:       "ProbeReport",
						APIVersion: "kubeprober.erda.cloud/v1",
					},
				}); err != nil {
					klog.Errorf("delete Cluster(%s) ProbeReport(%s:%s) fail: %v", clusterName, clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces, task.Name, err)
					continue
				}
				klog.V(1).Infof("clear Cluster(%s) ProbeReport(%s:%s)", clusterName, clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces, task.Name)
			}
			// 删除 ProbeTask
			err = masterClient.Delete(ctx, &task)
			if err != nil {
				klog.Errorf("delete fail: %v", err)
				continue
			} else {
				klog.V(1).Infof("clear ProbeTask(%s:%s)", task.Namespace, task.Name)
			}
		}
	}
}

func gcProbe(period, namespace string, conf *rest.Config) {
	defer func() {
		if err := recover(); err != nil {
			klog.Errorf("recover gcProbeReport from err:%v", err)
			go gcProbe(period, namespace, conf)
		}
	}()
	p, err := time.ParseDuration(period)
	if err != nil {
		klog.Errorf("parse %s to time.Duration fail, err:%v", period, err)
		return
	}

	agentClients := make(map[string]client.Client)
	clusters := make(map[string]kubeproberv1.Cluster)
	masterClient, err := generateClient(conf)
	if err != nil {
		klog.Errorf("get k8s client fail, err:%v", err)
		return
	}

	for {
		time.Sleep(24 * time.Hour)
		klog.V(1).Info("Begin to GC Probe")
		ctx := context.Background()
		taskList := &kubeproberv1.ProbeTaskList{}
		err = masterClient.List(ctx, taskList, &client.ListOptions{Namespace: namespace})
		if err != nil {
			klog.Errorf("List ProbeTask fail, err:%v", err)
			return
		}
		for _, task := range taskList.Items {
			// 如果任务没有超时，不清理
			if time.Since(task.CreationTimestamp.Time) < p {
				continue
			}
			// 清理agent集群中的Probe
			for _, clusterName := range task.Spec.Cluster {
				if _, exist := agentClients[clusterName]; !exist {
					var cluster kubeproberv1.Cluster
					if err := masterClient.Get(ctx, types.NamespacedName{Namespace: namespace, Name: clusterName}, &cluster); err != nil {
						klog.Errorf("query Cluster(%s) fail: %v", clusterName, err)
						continue
					}
					// 获取客户端
					c, err := generateProbeClient(&cluster)
					if err != nil {
						klog.Errorf("get Cluster(%s) client fail: %v", clusterName, err)
						continue
					}
					agentClients[clusterName] = c
					clusters[clusterName] = cluster
				}

				// 删除 Probe
				// ProbeStatus, Job, Pod 等相关资源通过Owner关系，自动级联删除
				for _, probe := range task.Spec.Probes {
					if err := agentClients[clusterName].Delete(ctx, &kubeproberv1.Probe{
						ObjectMeta: metav1.ObjectMeta{
							Name:      fmt.Sprintf("%s-%s", probe.Name, task.Name),
							Namespace: clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces,
						},
						TypeMeta: metav1.TypeMeta{
							Kind:       "Probe",
							APIVersion: "kubeprober.erda.cloud/v1",
						},
					}); err != nil {
						klog.Errorf("delete Cluster(%s) Probe(%s:%s) fail: %v", clusterName, clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces, task.Name, err)
						continue
					}
					klog.V(1).Infof("clear Cluster(%s) Probe(%s:%s)", clusterName, clusters[clusterName].Spec.ClusterConfig.ProbeNamespaces, fmt.Sprintf("%s-%s", probe.Name, task.Name))
				}
			}
		}
	}
}
