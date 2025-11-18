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

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ProbeTaskSpec defines the desired state of Task
type ProbeTaskSpec struct {
	ProbeTaskTemplateSpec `json:",inline"`
}

// +genclient
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//
//+kubebuilder:printcolumn:name="CLUSTER",type="string",JSONPath=".spec.cluster"
//+kubebuilder:printcolumn:name="START",type="date",JSONPath=".metadata.creationTimestamp"
//+kubebuilder:printcolumn:name="END",type="date",JSONPath=".status.end_time"

// ProbeTask is the Schema for the probes API
type ProbeTask struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ProbeTaskSpec   `json:"spec,omitempty"`
	Status            ProbeTaskStatus `json:"status,omitempty"`
}

// key probeName, value completed
type ProbeComplete map[string]bool

// ProbeTaskStatus defines  how many  the task  execute count
type ProbeTaskStatus struct {
	State           string                   `json:"state,omitempty"`
	StartTime       *metav1.Time             `json:"start_time,omitempty"`
	EndTime         *metav1.Time             `json:"end_time,omitempty"`
	TimeOut         bool                     `json:"time_out,omitempty"`
	ClusterComplete map[string]ProbeComplete `json:"cluster_complete,omitempty"` // key clusterName, value clusterProbeComplete
}

const (
	STATE_INIT    = "INIT"
	STATE_RUNNING = "RUNNING"
	STATE_FINISH  = "FINISH"
	STATE_TIMEOUT = "TIMEOUT"
	STATE_FAILURE = "FAILURE"
	STATE_ALERTED = "ALERTED"
)

//+kubebuilder:object:root=true

// ProbeTaskList contains a list of Task
type ProbeTaskList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ProbeTask `json:"items,omitempty"`
}

func init() {
	SchemeBuilder.Register(&ProbeTask{}, &ProbeTaskList{})
}
