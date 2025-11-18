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
	"time"
)

const ()

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ProbeTaskTemplateSpec defines the desired state of Task
type ProbeTaskTemplateSpec struct {
	// 描述
	Description string `json:"description,omitempty"`
	// 创建人
	CreateFrom string `json:"create_from,omitempty"`
	// 任务超时时间
	Timeout time.Duration `json:"timeout"`
	// 关联的巡检项
	Probes []ProbeInner `json:"probe"`
	// 定时调度
	Schedule *Schedule `json:"schedule,omitempty"`
	Cluster  []string  `json:"cluster"`
}

type Schedule struct {
	Enable bool    `json:"enable"`
	Cron   *string `json:"cron"`
}
type ProbeInner struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Args        []string `json:"args"`
}

// ProbeTaskTemplateStatus defines the observed state of Probe
type ProbeTaskTemplateStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

// +genclient
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//
//+kubebuilder:printcolumn:name="CREATOR",type="string",JSONPath=".spec.create_from"
//+kubebuilder:printcolumn:name="DESCRIPTION",type="string",JSONPath=".spec.description"
//+kubebuilder:printcolumn:name="CLUSTER",type="string",JSONPath=".spec.schedule.cluster"
//+kubebuilder:printcolumn:name="CRON",type="string",JSONPath=".spec.schedule.cron"
//+kubebuilder:printcolumn:name="ENABLE_CRON",type="string",JSONPath=".spec.schedule.enable"
//+kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"

// ProbeTaskTemplate is the Schema for the probes API
type ProbeTaskTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              ProbeTaskTemplateSpec `json:"spec,omitempty"`
}

//+kubebuilder:object:root=true

// ProbeTaskTemplateList contains a list of Task
type ProbeTaskTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ProbeTaskTemplate `json:"items,omitempty"`
}

func init() {
	SchemeBuilder.Register(&ProbeTaskTemplate{}, &ProbeTaskTemplateList{})
}
