/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SingleDatabaseSpec defines the desired state of SingleDatabase.
type SingleDatabaseSpec struct {
	// Pod overlays the operator-generated Pod template.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Pod *corev1.PodTemplateSpec `json:"pod,omitempty"`

	// Replicas defines the number of database instances. Set to 0 to stop
	// the database while keeping its PersistentVolumeClaim. A stopped database
	// reports Ready=False, so components stop reconciling: scale them to 0
	// before the database, and start the database before them.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1
	Replicas *int32 `json:"replicas,omitempty"`

	// Service defines the configuration for the component Service.
	// +optional
	Service *ServiceTemplate `json:"service,omitempty"`

	// Storage overlays the operator-generated persistent volume claim spec.
	// +optional
	Storage *corev1.PersistentVolumeClaimSpec `json:"storage,omitempty"`
}

// SingleDatabaseStatus defines the observed state of SingleDatabase.
type SingleDatabaseStatus struct {
	// Conditions include Ready and its current reconciliation reason.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ResolvedDatabase exposes the resolved database connection parameters.
	// +optional
	ResolvedDatabase *ResolvedDatabase `json:"resolvedDatabase,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=singledatabases,scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// SingleDatabase is the Schema for the singledatabases API.
type SingleDatabase struct {
	metav1.TypeMeta `json:",inline"`

	// Metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// Spec defines the desired state of SingleDatabase.
	// +required
	Spec SingleDatabaseSpec `json:"spec"`

	// Status defines the observed state of SingleDatabase.
	// +optional
	Status SingleDatabaseStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// SingleDatabaseList contains a list of SingleDatabase.
type SingleDatabaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []SingleDatabase `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SingleDatabase{}, &SingleDatabaseList{})
}

func (c *SingleDatabase) GetConditions() *[]metav1.Condition { return &c.Status.Conditions }
