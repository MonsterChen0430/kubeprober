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
	"context"
	"github.com/go-logr/logr"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

// TaskReconciler reconciles a Task object
type ProbeReportReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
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
func (r *ProbeReportReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	var record kubeproberv1.ProbeStatus
	if err := r.Get(ctx, req.NamespacedName, &record); err != nil {
		klog.Error(err)
		return ctrl.Result{}, nil
	}

	if len(record.Spec.Checkers) == 0 {
		return ctrl.Result{}, nil
	}
	reportName, ok := record.Labels[kubeproberv1.ProbeReportName]
	if !ok {
		klog.Error("probestatus must have reportName")
		return ctrl.Result{}, nil
	}

	var report kubeproberv1.ProbeReport
	if err := r.Get(ctx, types.NamespacedName{
		Namespace: record.GetNamespace(),
		Name:      reportName,
	}, &report); err != nil {
		klog.Error(err)
		return ctrl.Result{}, nil
	}

	if record.Status.Finished {
		for {
			klog.Info("patch probe items loop!!!")
			report.Status.Checkers = append(report.Status.Checkers, record.Spec.Checkers...)
			// 计算report result

			var ProbeCount, ItemsCount, ErrorCount, WarningCount, PassingRate int
			for _, checker := range report.Status.Checkers {
				switch checker.Status {
				case kubeproberv1.CheckerStatusWARN:
					WarningCount++
				case kubeproberv1.CheckerStatusError:
					ErrorCount++
				}
				ItemsCount++
			}
			ProbeCount = len(report.Spec.Probes)
			PassingRate = int(float64(ItemsCount-ErrorCount) / float64(ItemsCount) * 100)
			report.Spec.Result = kubeproberv1.ProbeReportResult{
				ProbeCount:   ProbeCount,
				ItemsCount:   ItemsCount,
				ErrorCount:   ErrorCount,
				WarningCount: WarningCount,
				PassingRate:  PassingRate,
			}
			if err := r.Update(ctx, &report); err != nil {
				if apierrors.IsConflict(err) {
					klog.Error(err)
					if err := r.Get(ctx, types.NamespacedName{
						Namespace: record.GetNamespace(),
						Name:      reportName,
					}, &report); err != nil {
						klog.Error(err)
						return ctrl.Result{}, nil
					}
					continue
				}
				klog.Error(err)
			}
			// 关联报告
			record.OwnerReferences = append(record.OwnerReferences, metav1.OwnerReference{
				Name:       report.Name,
				Kind:       report.Kind,
				APIVersion: report.APIVersion,
				UID:        report.UID,
			})
			if err := r.Update(ctx, &record); err != nil {
				klog.Error(err)
			}
			break
		}
	}
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller wibth the Manager.
func (r *ProbeReportReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubeproberv1.ProbeStatus{}).WithEventFilter(&ProbeStatusPredicate{}).
		//Watches(&source.Kind{Type: &kubeproberv1.ProbeReport{}}, &handler.EnqueueRequestForObject{}).
		Complete(r)
}

type ProbeStatusPredicate struct {
	predicate.Funcs
}

func (rl *ProbeStatusPredicate) Update(e event.UpdateEvent) bool {
	klog.Errorf("ReportPredicate update\n")
	oldObject := e.ObjectOld.(*kubeproberv1.ProbeStatus)
	newObject := e.ObjectNew.(*kubeproberv1.ProbeStatus)
	return !oldObject.Status.Finished && newObject.Status.Finished

}

func (rl *ProbeStatusPredicate) Create(e event.CreateEvent) bool {
	klog.Errorf("create create\n")
	return false
}

func (rl *ProbeStatusPredicate) Delete(e event.DeleteEvent) bool {
	klog.Errorf("delete delete\n")
	return false
}

func (rl *ProbeStatusPredicate) Generic(e event.GenericEvent) bool {
	klog.Errorf("generic generic\n")
	return true
}
