package app

import (
	"context"
	"fmt"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-agent/options"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-agent/webserver"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-agent/controllers"
	"go.uber.org/zap/zapcore"
	batchv1beta1 "k8s.io/api/batch/v1beta1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"testing"
)

func TestRun(t *testing.T) {
	MockServer(context.Background())
}
func OutOfClusterConfig(path string) *rest.Config {
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		fmt.Println(err)
	}
	return kubeConfig
}
func MockServer(ctx context.Context) error {
	opts := options.ProbeAgentConf
	opts.ProbeStatusReportUrl = "http://10.0.12.66:8082/probe-status"
	zapopt := zap.Options{
		Development: true,
		Level:       zapcore.Level(-opts.DebugLevel),
	}
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&zapopt)))

	setupLog.V(int(opts.DebugLevel)).Info("", "log level", opts.DebugLevel)
	// setupLog.Info("probe agent", "config", opts)

	// listwatch pod for failed probe pod, listwatch cronjob for reconcile
	// TODO: add list label selector in related controller & merge them here
	newCacheFunc := cache.BuilderWithOptions(cache.Options{
		SelectorsByObject: cache.SelectorsByObject{
			&corev1.Pod{}: {
				Label: labels.SelectorFromSet(labels.Set{kubeproberv1.LabelKeyApp: kubeproberv1.LabelValueApp}),
			},
			&batchv1beta1.CronJob{}: {
				Label: labels.SelectorFromSet(labels.Set{kubeproberv1.LabelKeyApp: kubeproberv1.LabelValueApp}),
			},
		},
	})

	mgr, err := ctrl.NewManager(OutOfClusterConfig("D:\\repo\\gitrepo\\kubeprober\\cmd\\probe-master\\app\\config"), ctrl.Options{
		Scheme:                 scheme,
		MetricsBindAddress:     opts.MetricsAddr,
		Port:                   9445,
		HealthProbeBindAddress: opts.HealthProbeAddr,
		LeaderElection:         opts.EnableLeaderElection,
		LeaderElectionID:       "probe-agent",
		Namespace:              opts.GetNamespace(),
		NewCache:               newCacheFunc,
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		return fmt.Errorf("start manager failed, error: %v", err)
	}

	if err = (&controllers.ProbeReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Probe")
		return fmt.Errorf("create probe controller failed, error: %v", err)
	}

	if err = (&controllers.ProbeStatusReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "ProbeResult")
		return fmt.Errorf("create probe status controller failed, error: %v", err)
	}
	if err = (&controllers.ProbeReportReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "ProbeResult")
		return fmt.Errorf("create probe status controller failed, error: %v", err)
	}
	//+kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		return fmt.Errorf("set up health check failed, error: %v", err)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		return fmt.Errorf("set ready check failed, error: %v", err)
	}

	setupLog.Info("starting probe server")
	s := webserver.NewMockServer(mgr.GetClient(), opts.ProbeListenAddr)
	s.Start(opts.ProbeMasterAddr, opts.ClusterName)

	setupLog.Info("starting manager")
	if err := mgr.Start(ctx); err != nil {
		setupLog.Error(err, "problem running manager")
		return fmt.Errorf("running managet failed, error: %v", err)
	}
	setupLog.Info("start manager successfully")
	return nil
}
