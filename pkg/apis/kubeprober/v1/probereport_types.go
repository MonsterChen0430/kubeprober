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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const ()

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ProbeReportSpec defines the desired state of Report
type ProbeReportSpec struct {
	// 描述
	Description string `json:"description,omitempty"`
	// 集群
	Cluster string `json:"cluster,omitempty"`
	// 关联的巡检项
	Probes []ProbeInner      `json:"probes,omitempty"`
	Result ProbeReportResult `json:"result,omitempty"`
}

// ProbeReportResult defines  how many  the task  execute count
type ProbeReportResult struct {
	ProbeCount   int `json:"probe_count,omitempty"`
	ItemsCount   int `json:"items_count,omitempty"`
	ErrorCount   int `json:"error_count,omitempty"`
	WarningCount int `json:"warning_count,omitempty"`
	PassingRate  int `json:"passing_rate,omitempty"`
}

// +genclient
//+kubebuilder:object:root=true
//
//+kubebuilder:printcolumn:name="PROBE_COUNT",type="string",JSONPath=".spec.result.probe_count"
//+kubebuilder:printcolumn:name="CHECK_ITEMS",type="string",JSONPath=".spec.result.items_count"
//+kubebuilder:printcolumn:name="ERROR_COUNT",type="string",JSONPath=".spec.result.error_count"
//+kubebuilder:printcolumn:name="WARNING_COUNT",type="string",JSONPath=".spec.result.warning_count"
//+kubebuilder:printcolumn:name="PASS_RATE",type="string",JSONPath=".spec.result.passing_rate"

// ProbeReport is the Schema for the probes API
type ProbeReport struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ProbeReportSpec   `json:"spec,omitempty"`
	Status            ProbeReportStatus `json:"status,omitempty"`
}
type ProbeReportStatus struct {
	Checkers   []ProbeCheckerStatus `json:"checkers,omitempty"`
	Finished   bool                 `json:"finished,omitempty"`
	FinishTime *metav1.Time         `json:"finish_time,omitempty"`
	Error      ClusterProbeError    `json:"error,omitempty"`
}

//+kubebuilder:object:root=true

// ProbeReportList contains a list of Report
type ProbeReportList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ProbeReport `json:"items,omitempty"`
}

func init() {
	SchemeBuilder.Register(&ProbeReport{}, &ProbeReportList{})
}
