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

package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"k8s.io/client-go/util/retry"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/k8sclient"
	dialclient "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/tunnel-client"

	"github.com/gorilla/mux"
	"github.com/rancher/remotedialer"
	"gitlab.myhexin.com/k8s/kubeprober/apistructs"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	_ "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/k8sclient"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/klog"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const DINGDING_ALERT_NAME = "dingding"

func clusterRegister(server *remotedialer.Server, rw http.ResponseWriter, req *http.Request) {
	server.ServeHTTP(rw, req)
}

func heartbeat(rw http.ResponseWriter, req *http.Request) {
	hbData := apistructs.HeartBeatReq{}
	cluster := &kubeproberv1.Cluster{}
	var err error

	if err := json.NewDecoder(req.Body).Decode(&hbData); err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	clusterSpec := kubeproberv1.Cluster{
		Spec: kubeproberv1.ClusterSpec{
			K8sVersion: hbData.Version,
			ClusterConfig: kubeproberv1.ClusterConfig{
				Address:         hbData.Address,
				Token:           hbData.Token,
				CACert:          hbData.CaData,
				CertData:        hbData.CertData,
				KeyData:         hbData.KeyData,
				ProbeNamespaces: hbData.ProbeNamespace,
			},
		},
	}
	err = k8sclient.RestClient.Get(context.Background(), client.ObjectKey{
		Namespace: metav1.NamespaceDefault,
		Name:      hbData.Name,
	}, cluster)

	if apierrors.IsNotFound(err) {
		clusterSpec.ObjectMeta = metav1.ObjectMeta{
			Name:      hbData.Name,
			Namespace: metav1.NamespaceDefault,
		}
		if err = k8sclient.RestClient.Create(context.Background(), &clusterSpec); err != nil {
			errMsg := fmt.Sprintf("[heartbeat] failed to create cluster [%s]: %+v\n", hbData.Name, err)
			rw.Write([]byte(errMsg))
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
	} else {
		patch, _ := json.Marshal(clusterSpec)
		err = k8sclient.RestClient.Patch(context.Background(), &kubeproberv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      hbData.Name,
				Namespace: metav1.NamespaceDefault,
			},
		}, client.RawPatch(types.MergePatchType, patch))
		if err != nil {
			errMsg := fmt.Sprintf("[heartbeat] patch cluster[%s] spec error: %+v\n", hbData.Name, err)
			klog.Errorf(errMsg)
			rw.Write([]byte(errMsg))
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	statusPatchBody := kubeproberv1.Cluster{
		Status: kubeproberv1.ClusterStatus{
			HeartBeatTimeStamp: time.Now().In(loc).Format("2006-01-02 15:04:05"),
			NodeCount:          hbData.NodeCount,
			Checkers:           hbData.Checkers,
		},
	}
	statusPatch, _ := json.Marshal(statusPatchBody)
	err = k8sclient.RestClient.Status().Patch(context.Background(), &kubeproberv1.Cluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      hbData.Name,
			Namespace: metav1.NamespaceDefault,
		},
	}, client.RawPatch(types.MergePatchType, statusPatch))
	if err != nil {
		errMsg := fmt.Sprintf("[heartbeat] patch cluster[%s] status error: %+v\n", hbData.Name, err)
		klog.Errorf(errMsg)
		rw.Write([]byte(errMsg))
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	rw.WriteHeader(http.StatusOK)
	return
}

func Start(ctx context.Context, cli client.Client, probeTaskStatusCh chan apistructs.ProbeFinishReq, probeNamespace string, cfg *Config) error {
	var dingdingAlert *kubeproberv1.Alert
	//var err error

	handler := remotedialer.New(Authorizer, remotedialer.DefaultErrorWriter)
	handler.ClientConnectAuthorizer = func(proto, address string) bool {
		if strings.HasSuffix(proto, "::tcp") {
			return true
		}
		if strings.HasSuffix(proto, "::unix") {
			return address == "/var/run/docker.sock"
		}
		if strings.HasSuffix(proto, "::npipe") {
			return address == "//./pipe/docker_engine"
		}
		return false
	}
	// TODO: support handler.AddPeer
	router := mux.NewRouter()
	router.Handle("/clusterdialer", handler)
	router.Path("/heartbeat").Methods(http.MethodPost).HandlerFunc(heartbeat)
	router.HandleFunc("/clusteragent/connect", func(rw http.ResponseWriter,
		req *http.Request) {
		clusterRegister(handler, rw, req)
	})

	//proxy dingding alert
	//if dingdingAlert, err = getDingDingAlert(); err != nil {
	//	klog.Errorf("failed to get dingding alert crd: %+v\n", err)
	//}
	//router.HandleFunc("/robot/send", func(rw http.ResponseWriter,
	//	req *http.Request) {
	//	dingding.ProxyAlert(rw, req, dingdingAlert)
	//})

	router.HandleFunc("/collect", func(rw http.ResponseWriter,
		req *http.Request) {
		collectProbeStatus(ctx, rw, req, dingdingAlert, cli)
	})
	router.HandleFunc("/finish", func(rw http.ResponseWriter,
		req *http.Request) {
		probeFinish(ctx, rw, req, probeTaskStatusCh)
	})
	router.HandleFunc("/generate-report", func(resp http.ResponseWriter, req *http.Request) {
		generateTaskReport(ctx, resp, req, cli, probeNamespace)
	})

	server := &http.Server{
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
		Addr:    cfg.Listen,
		Handler: router,
	}
	go paasClusterSync(cfg)
	return server.ListenAndServe()
}

func getDingDingAlert() (*kubeproberv1.Alert, error) {
	alert := &kubeproberv1.Alert{}
	var err error

	if err = k8sclient.RestClient.Get(context.Background(), client.ObjectKey{
		Namespace: metav1.NamespaceDefault,
		Name:      DINGDING_ALERT_NAME,
	}, alert); err != nil {
		return nil, err
	}

	return alert, nil
}

func collectProbeStatus(ctx context.Context, rw http.ResponseWriter, req *http.Request, alert *kubeproberv1.Alert, cli client.Client) {
	ps := apistructs.CollectProbeStatusReq{}
	var err error

	if err = json.NewDecoder(req.Body).Decode(&ps); err != nil {
		errMsg := fmt.Sprintf("receive probe status err: %+v\n", err)
		klog.Errorf(errMsg)
		rw.WriteHeader(http.StatusBadRequest)
		rw.Write([]byte(errMsg))
		return
	}

	//todo we can use alert to vanish\email\otherwise in future, but now don't use.
	//if alert.Spec.Token == "" || alert.Spec.Sign == "" {
	//	return
	//}
	//if ps.Status == "ERROR" {
	//if err = dingding.SendAlert(&ps, alert); err != nil {
	//	errMsg := fmt.Sprintf("rr: %+v\n", err)
	//klog.Errorf(errMsg)
	//}
	//}

	klog.V(1).Info(ps)
	rw.WriteHeader(http.StatusOK)
	return
}

func probeFinish(ctx context.Context, rw http.ResponseWriter, req *http.Request, probeTaskStatusCh chan apistructs.ProbeFinishReq) {
	ps := apistructs.ProbeFinishReq{}
	var err error

	if err = json.NewDecoder(req.Body).Decode(&ps); err != nil {
		errMsg := fmt.Sprintf("receive probe status err: %+v\n", err)
		klog.Errorf(errMsg)
		rw.WriteHeader(http.StatusBadRequest)
		rw.Write([]byte(errMsg))
		return
	}

	select {
	case <-time.After(10 * time.Second):
		klog.Errorf("handle ProbeTask(%s) Cluster(%s) Probe(%s) timeout", ps.TaskName, ps.ClusterName, ps.ProbeName)
	case probeTaskStatusCh <- ps:
		klog.V(3).Infof("handle ProbeTask(%s) Cluster(%s) Probe(%s) succeed", ps.TaskName, ps.ClusterName, ps.ProbeName)
	}

	rw.WriteHeader(http.StatusOK)
	return
}

type tmpClusterCli struct {
	Cli            client.Client
	Error          string
	ProbeNamespace string
}

func generateTaskReport(ctx context.Context, resp http.ResponseWriter, req *http.Request, metaCli client.Client, probeNamespace string) {
	gtrr := apistructs.GenerateTaskReportReq{}
	var err error
	if err = json.NewDecoder(req.Body).Decode(&gtrr); err != nil {
		fmt.Println(err)
		errMsg := fmt.Sprintf("receive GenerateTaskReportReq err: %+v\n", err)
		klog.Errorf(errMsg)
		resp.WriteHeader(http.StatusBadRequest)
		resp.Write([]byte(errMsg))
		return
	}
	// 任务列表
	var tasks []*kubeproberv1.ProbeTask
	if gtrr.TaskName != "" && gtrr.TaskNamespace != "" {
		probeTask := &kubeproberv1.ProbeTask{}
		if err = metaCli.Get(ctx, client.ObjectKey{Namespace: gtrr.TaskNamespace, Name: gtrr.TaskName}, probeTask); err != nil {
			errMsg := fmt.Sprintf("get ProbeTask err: %+v\n", err)
			klog.Errorf(errMsg)
			resp.WriteHeader(http.StatusInternalServerError)
			resp.Write([]byte(errMsg))
			return
		}
		tasks = append(tasks, probeTask.DeepCopy())
	} else {
		probeTaskList := &kubeproberv1.ProbeTaskList{}
		if err = metaCli.List(ctx, probeTaskList); err != nil {
			errMsg := fmt.Sprintf("get ProbeTask err: %+v\n", err)
			klog.Errorf(errMsg)
			resp.WriteHeader(http.StatusBadRequest)
			resp.Write([]byte(errMsg))
			return
		}
		for _, probeTask := range probeTaskList.Items {
			tasks = append(tasks, probeTask.DeepCopy())
		}
	}
	// 集群客户端列表
	clis := make(map[string]tmpClusterCli)
	if gtrr.ClusterName != "" {
		clis[gtrr.ClusterName] = generateProbeCliInfo(ctx, metaCli, probeNamespace, gtrr.ClusterName)
	} else {
		for _, probeTask := range tasks {
			for clusterName := range probeTask.Status.ClusterComplete {
				if _, ok := clis[clusterName]; ok {
					continue
				}
				clis[clusterName] = generateProbeCliInfo(ctx, metaCli, probeNamespace, clusterName)
			}
		}
	}
	// 获取巡检任务ProbeTask在各个集群中对应的巡检报告ProbeReport
	wg := &sync.WaitGroup{}
	gtrResp := apistructs.GenerateTaskReportResp{}
	ch := make(chan *kubeproberv1.ProbeReport)
	for _, probeTask := range tasks {
		for clusterName := range probeTask.Status.ClusterComplete {
			wg.Add(1)
			go func(clusterName, probeTaskName string) {
				if probeTask.Status.Error[clusterName].ClusterErr != "" {
					ch <- &kubeproberv1.ProbeReport{
						Spec: kubeproberv1.ProbeReportSpec{
							Cluster: clusterName,
						},
						Status: kubeproberv1.ProbeReportStatus{
							Error: probeTask.Status.Error[clusterName],
						},
					}
					return
				}
				// 获取agent集群客户端
				clusterCliInfo := clis[clusterName]
				if clusterCliInfo.Cli == nil {
					rep := &kubeproberv1.ProbeReport{
						Spec: kubeproberv1.ProbeReportSpec{
							Cluster: clusterName,
						},
						Status: kubeproberv1.ProbeReportStatus{
							Error: probeTask.Status.Error[clusterName],
						},
					}
					rep.Status.Error.ClusterErr += clusterCliInfo.Error
					ch <- rep
					return
				}
				// 获取agent集群巡检报告
				probeReport := &kubeproberv1.ProbeReport{}
				reportName := fmt.Sprintf(probeTaskName)
				if err = clusterCliInfo.Cli.Get(ctx, types.NamespacedName{Namespace: clusterCliInfo.ProbeNamespace, Name: reportName}, probeReport); err != nil {
					rep := &kubeproberv1.ProbeReport{
						Spec: kubeproberv1.ProbeReportSpec{
							Cluster: clusterName,
						},
						Status: kubeproberv1.ProbeReportStatus{
							Error: probeTask.Status.Error[clusterName],
						},
					}
					rep.Status.Error.ClusterErr += fmt.Sprintf("get agentProbeReport err: %+v", err)
					ch <- rep
					return
				}
				probeReport.Status.Error = probeTask.Status.Error[clusterName]
				ch <- probeReport
			}(clusterName, probeTask.Name)
		}
	}
	go func() {
		for rep := range ch {
			gtrResp = append(gtrResp, rep)
			wg.Done()
		}
	}()
	wg.Wait()
	defer close(ch)
	respBody, err := json.Marshal(gtrResp)
	if err != nil {
		errMsg := fmt.Sprintf("marshal []ProbeReport err: %+v\n", err)
		klog.Errorf(errMsg)
		resp.WriteHeader(http.StatusBadRequest)
		resp.Write([]byte(errMsg))
		return
	}
	resp.WriteHeader(http.StatusOK)
	resp.Write(respBody)
	return
}

func generateProbeCliInfo(ctx context.Context, metaCli client.Client, probeNamespace, clusterName string) tmpClusterCli {
	// 获取agent集群定义
	var cluster kubeproberv1.Cluster
	if err := metaCli.Get(ctx, types.NamespacedName{Namespace: probeNamespace, Name: clusterName}, &cluster); err != nil {
		return tmpClusterCli{
			Cli:            nil,
			Error:          fmt.Sprintf("get agentCluster resource err: %+v", err),
			ProbeNamespace: "",
		}
	}
	// 获取agent集群客户端
	agentCli, err := generateProbeClient(&cluster)
	if err != nil {
		return tmpClusterCli{
			Cli:            nil,
			Error:          fmt.Sprintf("get agentCluster client err: %+v", err),
			ProbeNamespace: cluster.Spec.ClusterConfig.ProbeNamespaces,
		}
	} else {
		return tmpClusterCli{
			Cli:            agentCli,
			Error:          "",
			ProbeNamespace: cluster.Spec.ClusterConfig.ProbeNamespaces,
		}
	}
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
	c, err = client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		klog.Errorf("failed to generate dialer k8s client for cluster %s, %+v\n", err, cluster.Name)
		return nil, err
	}
	return c, nil
}

func paasClusterSync(cfg *Config) {
	cli := NewHTTPClient(cfg)
	pc := NewPaasPlatformClient(cfg, cli)
	t := time.NewTicker(cfg.ClusterSyncCycle)

	for {
		select {
		case _ = <-t.C:
			clusters, err := pc.GetClustersList()
			if err != nil {
				klog.Error(err)
				break
			}
			createCluster(clusters)
		}
	}
}
func createCluster(clusters []ClusterListItem) {
	for _, clusterDetail := range clusters {
		cluster := &kubeproberv1.Cluster{}
		labels := map[string]string{"cluster/level": clusterDetail.ClusterLevel}

		err := k8sclient.RestClient.Get(context.Background(), client.ObjectKey{
			Namespace: metav1.NamespaceDefault,
			Name:      clusterDetail.ClusterCode,
		}, cluster)
		if apierrors.IsNotFound(err) {
			clusterSpec := kubeproberv1.Cluster{
				ObjectMeta: metav1.ObjectMeta{Name: clusterDetail.ClusterCode, Namespace: metav1.NamespaceDefault,
					Labels: labels,
				},
			}
			//不存在，创建
			if err = k8sclient.RestClient.Create(context.Background(), &clusterSpec); err != nil {
				klog.Errorf("[cluster sync] failed to create cluster [%s]: %+v\n", clusterDetail.ClusterCode, err)
			}
		}
		if err == nil {
			if err = retry.RetryOnConflict(retry.DefaultRetry, func() error {
				c := &kubeproberv1.Cluster{}
				er := k8sclient.RestClient.Get(context.Background(), client.ObjectKey{
					Namespace: metav1.NamespaceDefault,
					Name:      clusterDetail.ClusterCode,
				}, c)
				if er == nil {
					c.Labels = labels
					return k8sclient.RestClient.Update(context.Background(), c)
				}
				return er
			}); err != nil {
				klog.Errorf("[cluster sync] failed to patch cluster [%s]: %+v\n", clusterDetail.ClusterCode, err)
			}
		}
	}
}
