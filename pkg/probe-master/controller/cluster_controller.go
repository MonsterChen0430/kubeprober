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
	"encoding/base64"
	"reflect"
	"strings"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/klog"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	dialclient "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/tunnel-client"
)

var ReconnectCount = 0

// ClusterReconciler reconciles a Cluster object
type ClusterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=clusters,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=clusters/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=alerts,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=alerts/status,verbs=get;update;patch
//+kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kubeprober.erda.cloud,resources=clusters/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Cluster object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.8.3/pkg/reconcile
func (r *ClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var err error

	cluster := &kubeproberv1.Cluster{}
	if err = r.Get(ctx, req.NamespacedName, cluster); err != nil {
		klog.Errorf("get cluster spec [%s] error:  %+v\n", req.Name, err)
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ClusterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubeproberv1.Cluster{}).WithEventFilter(&ClusterPredicate{}).
		Complete(r)
}

func IsContain(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

func updateCmForCluster(cluster *kubeproberv1.Cluster) error {
	var err error
	var c client.Client
	cmData := make(map[string]string)

	c, err = GenerateProbeClient(cluster)
	if err != nil {
		return err
	}

	for _, v := range cluster.Spec.ExtraInfo {
		cmData[v.Name] = v.Value
	}
	cm := &corev1.ConfigMap{}
	if err = c.Get(context.Background(), client.ObjectKey{
		Name:      kubeproberv1.ExtraCMName,
		Namespace: cluster.Spec.ClusterConfig.ProbeNamespaces,
	}, cm); err != nil {
		klog.Errorf("failed to get extra configmap for remote cluster:  %+v\n", err)
		if apierrors.IsNotFound(err) {
			if err = c.Create(context.Background(), &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{
					Name:      kubeproberv1.ExtraCMName,
					Namespace: cluster.Spec.ClusterConfig.ProbeNamespaces,
				},
				Data: cmData,
			}); err != nil {
				return err
			}
		} else {
			return err
		}
	}

	//update extravar configmap
	cm.Data = cmData
	if err = c.Update(context.Background(), cm); err != nil {
		return err
	}

	return nil
}

// Generate k8sclient of cluster
func GenerateProbeClient(cluster *kubeproberv1.Cluster) (client.Client, error) {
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
			CaData:  cluster.Spec.ClusterConfig.CACert,
		})
		if err != nil {
			klog.Errorf("failed to generate dialer rest config for cluster %s, %+v\n", err, cluster.Name)
			return nil, err
		}
	} else {
		config, err = dialclient.GetDialerRestConfig(cluster.Name, &dialclient.ManageConfig{
			Type:     dialclient.ManageProxy,
			Address:  cluster.Spec.ClusterConfig.Address,
			CertData: cluster.Spec.ClusterConfig.CertData,
			KeyData:  cluster.Spec.ClusterConfig.KeyData,
			CaData:   cluster.Spec.ClusterConfig.CACert,
		})
		if err != nil {
			klog.Errorf("failed to generate dialer rest config for cluster %s, %+v\n", err, cluster.Name)
			return nil, err
		}
	}
	scheme := runtime.NewScheme()
	kubeproberv1.AddToScheme(scheme)
	clientgoscheme.AddToScheme(scheme)
	for count := 0; count < ReconnectCount; count++ {
		c, err = client.New(config, client.Options{Scheme: scheme})
		if err != nil {
			klog.Errorf("failed to generate dialer k8s client for cluster %s, %+v\n", err, cluster.Name)
			continue
		}
	}
	if err != nil {
		klog.Errorf("failed to generate dialer k8s client for cluster %s, %+v\n", err, cluster.Name)
		return nil, err
	}
	return c, nil
}

type ClusterPredicate struct {
	predicate.Funcs
}

func (rl *ClusterPredicate) Update(e event.UpdateEvent) bool {
	//only label or extrainfo changed event hadnled
	ns := e.ObjectNew.GetNamespace()
	if ns != metav1.NamespaceDefault {
		return false
	}
	if !reflect.DeepEqual(e.ObjectNew.GetLabels(), e.ObjectOld.GetLabels()) {
		return true
	}
	oldobj, ok1 := e.ObjectOld.(*kubeproberv1.Cluster)
	newobj, ok2 := e.ObjectNew.(*kubeproberv1.Cluster)
	if ok1 && ok2 {
		if !reflect.DeepEqual(oldobj.Spec.ExtraInfo, newobj.Spec.ExtraInfo) {
			return true
		}
	}
	return false
}

func (rl *ClusterPredicate) Create(e event.CreateEvent) bool {
	ns := e.Object.GetNamespace()
	if ns != metav1.NamespaceDefault {
		return false
	}
	return true
}

func (rl *ClusterPredicate) Delete(e event.DeleteEvent) bool {
	ns := e.Object.GetNamespace()
	if ns != metav1.NamespaceDefault {
		return false
	}
	return true
}

func (rl *ClusterPredicate) Generic(e event.GenericEvent) bool {
	ns := e.Object.GetNamespace()
	if ns != metav1.NamespaceDefault {
		return false
	}
	return true
}
