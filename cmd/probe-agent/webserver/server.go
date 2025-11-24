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

package webserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logger "sigs.k8s.io/controller-runtime/pkg/log"

	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-agent/controllers"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/probe-master/k8sclient"
)

const (
	collectProbeStatusSuffix = "/collect"
	probeFinishSuffix        = "/finish"
	clusterInfoCm            = "dice-cluster-info"
)

type Server struct {
	client          client.Client
	ProbeListenAddr string // the listen address, such as ":80"
}

func NewServer(c client.Client, addr string) Server {
	s := Server{client: c, ProbeListenAddr: addr}
	return s
}

func (s *Server) getClusterFromCm() (string, error) {
	cm := &corev1.ConfigMap{}
	var err error
	if err = k8sclient.RestClient.Get(context.Background(), client.ObjectKey{
		Name:      clusterInfoCm,
		Namespace: metav1.NamespaceDefault,
	}, cm); err != nil {
		return "", err
	}
	return cm.Data["DICE_CLUSTER_NAME"], nil
}

func (s *Server) Start(masterAddr string, clusterName string) {
	var err error
	if clusterName == "" {
		if clusterName, err = s.getClusterFromCm(); err != nil {
			panic(err)
		}
		if clusterName == "" {
			panic("clusterName is not set or configmaps dice-cluster-info not found")
		}
	}
	go func() {
		// Accept status reports coming from external checker pods
		http.HandleFunc("/probe-status", func(w http.ResponseWriter, r *http.Request) {
			err := s.ProbeResultHandler(w, r, masterAddr, clusterName)
			if err != nil {
				logger.Log.Error(err, "probe-status endpoint error")
			}
		})

		// 提供查询接口：获取 ProbeReport
		http.HandleFunc("/probe-report", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				err := s.GetProbeReportHandler(w, r)
				if err != nil {
					logger.Log.Error(err, "get-probe-report endpoint error")
				}
			} else if r.Method == http.MethodPost {
				err := s.CreateProbeReportHandler(w, r)
				if err != nil {
					logger.Log.Error(err, "create-probe-report endpoint error")
				}
			} else if r.Method == http.MethodDelete {
				err := s.DeleteProbeReportHandler(w, r)
				if err != nil {
					logger.Log.Error(err, "delete-probe-report endpoint error")
				}
			} else {
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})

		// 提供 Probe 操作接口
		http.HandleFunc("/probe", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				err := s.CreateProbeHandler(w, r)
				if err != nil {
					logger.Log.Error(err, "create-probe endpoint error")
				}
			} else if r.Method == http.MethodDelete {
				err := s.DeleteProbeHandler(w, r)
				if err != nil {
					logger.Log.Error(err, "delete-probe endpoint error")
				}
			} else {
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})

		for {
			logger.Log.Info(fmt.Sprintf("starting web server on port: %s", s.ProbeListenAddr))
			err := http.ListenAndServe(s.ProbeListenAddr, nil)
			if err != nil {
				logger.Log.Error(err, "start web server failed", "ProbeListenAddr", s.ProbeListenAddr)
				time.Sleep(time.Second)
			}
		}

	}()
}

func (s Server) Client() client.Client {
	return s.client
}

func (s *Server) ProbeResultHandler(w http.ResponseWriter, r *http.Request, masterAddr string, clusterName string) error {
	b, err := ioutil.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		logger.Log.Error(err, "read request body failed", "body", string(b))
		return nil
	}
	rp := kubeproberv1.ReportProbeStatusSpec{}
	if err = json.Unmarshal(b, &rp); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		logger.Log.Error(err, "unmarshal request body failed", "body", string(b))
		return nil
	}
	for i := range rp.Checkers {
		s := strings.ToUpper(string(rp.Checkers[i].Status))
		rp.Checkers[i].Status = kubeproberv1.CheckerStatus(s)
	}
	logger.Log.Info(rp.ProbeName + rp.ProbeNamespace + "00000000000000")

	// 创建/更新ProbeStatus
	err = controllers.ReportProbeResult(s.client, rp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		logger.Log.Error(err, "process probe item status failed", "probe item status", rp)
		return nil
	}

	// 返回
	w.WriteHeader(http.StatusOK)
	logger.Log.Info(fmt.Sprintf("process probe item status successfully, key: %s/%s/%s", rp.ProbeNamespace, rp.ProbeName, rp.Name))
	return nil
}

// GetProbeReportHandler 获取 ProbeReport
func (s *Server) GetProbeReportHandler(w http.ResponseWriter, r *http.Request) error {
	// 1. 解析查询参数
	name := r.URL.Query().Get("name")
	namespace := r.URL.Query().Get("namespace")
	if name == "" || namespace == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("name and namespace are required"))
		return fmt.Errorf("name and namespace are required")
	}

	// 2. 使用 Agent 的 client（in-cluster config）查询 ProbeReport
	report := &kubeproberv1.ProbeReport{}
	if err := s.client.Get(context.Background(), client.ObjectKey{
		Namespace: namespace,
		Name:      name,
	}, report); err != nil {
		if apierrors.IsNotFound(err) {
			w.WriteHeader(http.StatusNotFound)
			return nil
		}
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("failed to get ProbeReport: %v", err)))
		return err
	}

	// 3. 返回 JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(report); err != nil {
		logger.Log.Error(err, "failed to encode ProbeReport")
		return err
	}

	return nil
}

// CreateProbeReportHandler 创建 ProbeReport
func (s *Server) CreateProbeReportHandler(w http.ResponseWriter, r *http.Request) error {
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("namespace is required"))
		return fmt.Errorf("namespace is required")
	}

	var report kubeproberv1.ProbeReport
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("failed to decode ProbeReport: %v", err)))
		return err
	}

	report.Namespace = namespace

	if err := s.client.Create(context.Background(), &report); err != nil {
		if apierrors.IsAlreadyExists(err) {
			w.WriteHeader(http.StatusConflict)
			return nil
		}
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("failed to create ProbeReport: %v", err)))
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(report); err != nil {
		logger.Log.Error(err, "failed to encode ProbeReport")
		return err
	}

	logger.Log.Info(fmt.Sprintf("create ProbeReport successfully: %s/%s", namespace, report.Name))
	return nil
}

// DeleteProbeReportHandler 删除 ProbeReport
func (s *Server) DeleteProbeReportHandler(w http.ResponseWriter, r *http.Request) error {
	name := r.URL.Query().Get("name")
	namespace := r.URL.Query().Get("namespace")
	if name == "" || namespace == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("name and namespace are required"))
		return fmt.Errorf("name and namespace are required")
	}

	report := &kubeproberv1.ProbeReport{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		TypeMeta: metav1.TypeMeta{
			Kind:       "ProbeReport",
			APIVersion: "kubeprober.erda.cloud/v1",
		},
	}

	if err := s.client.Delete(context.Background(), report); err != nil {
		if apierrors.IsNotFound(err) {
			w.WriteHeader(http.StatusNotFound)
			return nil
		}
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("failed to delete ProbeReport: %v", err)))
		return err
	}

	w.WriteHeader(http.StatusOK)
	logger.Log.Info(fmt.Sprintf("delete ProbeReport successfully: %s/%s", namespace, name))
	return nil
}

// CreateProbeHandler 创建 Probe
func (s *Server) CreateProbeHandler(w http.ResponseWriter, r *http.Request) error {
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("namespace is required"))
		return fmt.Errorf("namespace is required")
	}

	var probe kubeproberv1.Probe
	if err := json.NewDecoder(r.Body).Decode(&probe); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(fmt.Sprintf("failed to decode Probe: %v", err)))
		return err
	}

	probe.Namespace = namespace

	if err := s.client.Create(context.Background(), &probe); err != nil {
		if apierrors.IsAlreadyExists(err) {
			w.WriteHeader(http.StatusConflict)
			return nil
		}
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("failed to create Probe: %v", err)))
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(probe); err != nil {
		logger.Log.Error(err, "failed to encode Probe")
		return err
	}

	logger.Log.Info(fmt.Sprintf("create Probe successfully: %s/%s", namespace, probe.Name))
	return nil
}

// DeleteProbeHandler 删除 Probe
func (s *Server) DeleteProbeHandler(w http.ResponseWriter, r *http.Request) error {
	name := r.URL.Query().Get("name")
	namespace := r.URL.Query().Get("namespace")
	if name == "" || namespace == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("name and namespace are required"))
		return fmt.Errorf("name and namespace are required")
	}

	probe := &kubeproberv1.Probe{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		TypeMeta: metav1.TypeMeta{
			Kind:       "Probe",
			APIVersion: "kubeprober.erda.cloud/v1",
		},
	}

	if err := s.client.Delete(context.Background(), probe); err != nil {
		if apierrors.IsNotFound(err) {
			w.WriteHeader(http.StatusNotFound)
			return nil
		}
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("failed to delete Probe: %v", err)))
		return err
	}

	w.WriteHeader(http.StatusOK)
	logger.Log.Info(fmt.Sprintf("delete Probe successfully: %s/%s", namespace, name))
	return nil
}
