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

package app

import (
	"context"
	"flag"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gitlab.myhexin.com/k8s/kubeprober/apistructs"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-master/options"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/controller"
	proxyclient "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/proxy-client"
	server "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/tunnel-server"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/dao"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"k8s.io/klog"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")

	restConfigQPS   = flag.Int("rest-config-qps", 30, "QPS of rest config.")
	restConfigBurst = flag.Int("rest-config-burst", 50, "Burst of rest config.")
)

func init() {
	_ = clientgoscheme.AddToScheme(scheme)
	_ = kubeproberv1.AddToScheme(scheme)
	// +kubebuilder:scaffold:scheme
}

// NewCmdProbeMasterManager creates a *cobra.Command object with default parameters
func NewCmdProbeMasterManager(stopCh <-chan struct{}) *cobra.Command {
	ProbeMasterOptions := options.NewProbeMasterOptions()
	cmd := &cobra.Command{
		Use:   "probe-master",
		Short: "Launch probe-master",
		Long:  "Launch probe-master",
		Run: func(cmd *cobra.Command, args []string) {
			if ProbeMasterOptions.Version {
				//fmt.Printf("%s: %#v\n", "probe-master", projectinfo.Get())
				return
			}

			// 加载配置文件
			if err := ProbeMasterOptions.LoadConfig(); err != nil {
				setupLog.Error(err, "failed to load config file")
				os.Exit(1)
			}

			cmd.Flags().VisitAll(func(flag *pflag.Flag) {
				klog.V(1).Infof("FLAG: --%s=%q", flag.Name, flag.Value)
			})

			// 在 flag 解析后，处理 MySQL 可选字段（会合并配置文件的值）
			ProbeMasterOptions.PostParseMySQLFlags(cmd.Flags())

			Run(ProbeMasterOptions)
		},
	}

	ProbeMasterOptions.AddFlags(cmd.Flags())
	return cmd
}

func Run(opts *options.ProbeMasterOptions) {
	ctx := context.Background()

	// 初始化 MySQL 持久化：只有当 MySQL 启用且配置完整时才初始化
	var executionDAO *dao.ProbeExecutionDAO
	if opts.MySQL.Enable && opts.MySQL.Host != "" && opts.MySQL.Database != "" {
		// 处理可选字段，如果为 nil 则使用默认值
		port := 3306
		if opts.MySQL.Port != nil {
			port = *opts.MySQL.Port
		}
		user := "root"
		if opts.MySQL.User != nil {
			user = *opts.MySQL.User
		}
		password := ""
		if opts.MySQL.Password != nil {
			password = *opts.MySQL.Password
		}
		maxOpenConns := 10
		if opts.MySQL.MaxOpenConns != nil {
			maxOpenConns = *opts.MySQL.MaxOpenConns
		}
		maxIdleConns := 5
		if opts.MySQL.MaxIdleConns != nil {
			maxIdleConns = *opts.MySQL.MaxIdleConns
		}
		connMaxLifetime := time.Hour
		if opts.MySQL.ConnMaxLifetime != nil {
			connMaxLifetime = *opts.MySQL.ConnMaxLifetime
		}

		db, err := storage.InitDB(&storage.DBConfig{
			Host:            opts.MySQL.Host,
			Port:            port,
			User:            user,
			Password:        password,
			Database:        opts.MySQL.Database,
			MaxOpenConns:    maxOpenConns,
			MaxIdleConns:    maxIdleConns,
			ConnMaxLifetime: connMaxLifetime,
		})
		if err != nil {
			setupLog.Error(err, "failed to initialize mysql connection, MySQL persistence will be disabled")
			executionDAO = nil
		} else {
			executionDAO = dao.NewProbeExecutionDAO(db)
			setupLog.Info("MySQL persistence enabled", "host", opts.MySQL.Host, "database", opts.MySQL.Database)
		}
	} else {
		setupLog.Info("MySQL persistence disabled - execution records will not be persisted to database")
	}

	optts := zap.Options{
		Development: false,
	}
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&optts)))

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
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

	probeTaskStatusCh := make(chan apistructs.ProbeFinishReq, 100)

	// 创建代理配置（必需）
	var proxyConfig *proxyclient.ProxyConfig
	if opts.Config != nil && opts.Config.Proxy.Host != "" {
		proxyConfig = proxyclient.CreateProxyConfig(
			opts.Config.Proxy.Host,
			opts.Config.Proxy.AppKey,
			opts.Config.Proxy.AppSecret,
			opts.Config.Proxy.SignMethod,
			opts.Config.Proxy.Version,
			opts.Config.Proxy.Timeout,
		)
		setupLog.Info("Proxy client enabled", "host", opts.Config.Proxy.Host)
	} else if opts.AppKey != "" && opts.Secret != "" && opts.PaasHost != "" {
		// 兼容旧的方式：从命令行参数创建代理配置
		proxyConfig = proxyclient.CreateProxyConfig(
			opts.PaasHost,
			opts.AppKey,
			opts.Secret,
			"md5",
			"1.0",
			opts.HttpTimeout,
		)
		setupLog.Info("Proxy client enabled (from command line)", "host", opts.PaasHost)
	} else {
		setupLog.Error(nil, "ProxyConfig is required but not set. Please configure proxy settings in config file or command line arguments")
		os.Exit(1)
	}

	ptrController := &controller.ProbeTaskReconciler{
		Client:                 mgr.GetClient(),
		Scheme:                 mgr.GetScheme(),
		Namespace:              opts.Namespace,
		EnableProbeTaskTimeout: opts.EnableProbeTaskTimeout,
		ProbeTaskResult:        make(kubeproberv1.ProbeTaskComplete),
		Recorder:               mgr.GetEventRecorderFor("probe-task"),
		ExecutionDAO:           executionDAO,
		ProxyConfig:            proxyConfig,
	}
	if err = ptrController.SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "TaskRecord")
		os.Exit(1)
	}
	ptrController.StartProbeTaskResultMonitor(probeTaskStatusCh)

	controller.ReconnectCount = opts.ReconnectCount
	//if err = (&kubeproberv1.Cluster{}).SetupWebhookWithManager(mgr); err != nil {
	//	setupLog.Error(err, "unable to create webhook", "webhook", "Cluster")
	//	os.Exit(1)
	//}
	//
	//if err = (&kubeproberv1.Probe{}).SetupWebhookWithManager(mgr); err != nil {
	//	setupLog.Error(err, "unable to create webhook", "webhook", "Probe")
	//	os.Exit(1)
	//}

	// 定期 资源回收
	go gcProbe(opts.GCProbe, opts.Namespace, ctrl.GetConfigOrDie())
	go gcProbeReport(opts.GCProbeReport, opts.Namespace, ctrl.GetConfigOrDie())

	//+kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("liveness", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readiness", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	//start remote cluster dialer 启动服务端协程， 提供给 probe-agent 任务完成上报接口， 提供给 dashboard 巡检报告生成接口
	klog.Infof("starting probe-master remote dialer server on :8088")

	// 使用配置文件中的 Proxy 配置（如果配置了），否则使用命令行参数
	appKey := opts.AppKey
	secret := opts.Secret
	paasHost := opts.PaasHost
	httpTimeout := opts.HttpTimeout
	clusterSyncCycle := opts.ClusterSyncCycle

	if opts.Config != nil && opts.Config.Proxy.Host != "" {
		// 如果配置文件中配置了 Proxy，优先使用配置文件的值
		if opts.Config.Proxy.AppKey != "" {
			appKey = opts.Config.Proxy.AppKey
		}
		if opts.Config.Proxy.AppSecret != "" {
			secret = opts.Config.Proxy.AppSecret
		}
		if opts.Config.Proxy.Host != "" {
			paasHost = opts.Config.Proxy.Host
		}
		if opts.Config.Proxy.Timeout != 0 {
			httpTimeout = opts.Config.Proxy.Timeout
		}
		if opts.Config.Proxy.ClusterSyncCycle != 0 {
			clusterSyncCycle = opts.Config.Proxy.ClusterSyncCycle
		}
	}

	go server.Start(ctx, mgr.GetClient(), probeTaskStatusCh, opts.Namespace, &server.Config{
		Debug:            false,
		Timeout:          0,
		Listen:           opts.ProbeMasterListenAddr,
		AppKey:           appKey,
		Secret:           secret,
		ProxyChannelUrl:  opts.ProxyChannelUrl,
		PaasHost:         paasHost,
		HttpTimeout:      httpTimeout,
		ClusterSyncCycle: clusterSyncCycle,
	})

	setupLog.Info("starting manager")
	time.Sleep(10 * time.Second)
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}

}
