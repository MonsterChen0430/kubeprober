package app

import (
	"context"
	"fmt"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-master/options"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/controller"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/k8sclient"
	server "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/tunnel-server"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog"
	"os"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	ops := options.NewProbeMasterOptions()

	MockServer(ops)
}
func OutOfClusterConfig(path string) *rest.Config {
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		fmt.Println(err)
	}
	return kubeConfig
}
func MockServer(opts *options.ProbeMasterOptions) {

	ctx := context.Background()

	optts := zap.Options{
		Development: false,
	}
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&optts)))

	mgr, err := ctrl.NewManager(OutOfClusterConfig("D:\\repo\\gitrepo\\kubeprober\\cmd\\probe-master\\app\\config"), ctrl.Options{
		Scheme:                 scheme,
		MetricsBindAddress:     opts.MetricsAddr,
		Port:                   9443,
		HealthProbeBindAddress: opts.HealthProbeAddr,
		LeaderElection:         opts.EnableLeaderElection,
		LeaderElectionID:       "probe-master",
		//CertDir:                "config/cert/", //used to develop in local
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}
	k8sclient.RestClient = mgr.GetClient()
	if err = (&controller.ClusterReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Cluster")
		os.Exit(1)
	}

	if err = (&controller.ProbeReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Probe")
		os.Exit(1)
	}
	if err = (&controller.ProbeTaskReconciler{
		Client:    mgr.GetClient(),
		Scheme:    mgr.GetScheme(),
		Namespace: opts.Namespace,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "TaskRecord")
		os.Exit(1)
	}

	//if err = (&kubeproberv1.Cluster{}).SetupWebhookWithManager(mgr); err != nil {
	//	setupLog.Error(err, "unable to create webhook", "webhook", "Cluster")
	//	os.Exit(1)
	//}
	//
	//if err = (&kubeproberv1.Probe{}).SetupWebhookWithManager(mgr); err != nil {
	//	setupLog.Error(err, "unable to create webhook", "webhook", "Probe")
	//	os.Exit(1)
	//}
	//+kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	//start remote cluster dialer
	klog.Infof("starting probe-master remote dialer server on :8088")
	go server.Start(ctx, mgr.GetClient(), &server.Config{
		Debug:   false,
		Timeout: 0,
		Listen:  opts.ProbeMasterListenAddr,
	})

	setupLog.Info("starting manager")
	time.Sleep(10 * time.Second)
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}

}
