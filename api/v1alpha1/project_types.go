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

// ProjectBootstrapSpec defines the database bootstrap configuration.
type ProjectBootstrapSpec struct {
	// Enable controls whether the Project initializes the database.
	// When omitted, bootstrap is enabled.
	// +optional
	// +kubebuilder:default=true
	Enable *bool `json:"enable,omitempty"`

	// Pod overlays the Pod template used by the bootstrap Job.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Pod *corev1.PodTemplateSpec `json:"pod,omitempty"`
}

// ProjectPostgRESTSpec configures PostgREST settings shared by Rest and Studio.
// Each component's Config and Pod overlay can override these settings locally.
type ProjectPostgRESTSpec struct {
	// Schemas lists the database schemas exposed by PostgREST, separated by commas.
	// +optional
	// +kubebuilder:default="public,graphql_public"
	// +kubebuilder:validation:MinLength=1
	Schemas *string `json:"schemas,omitempty"`

	// MaxRows limits the number of rows returned by PostgREST.
	// +optional
	// +kubebuilder:default=1000
	// +kubebuilder:validation:Minimum=1
	MaxRows *int64 `json:"maxRows,omitempty"`

	// ExtraSearchPath lists additional schemas in the search path, separated by commas.
	// An explicit empty string disables the additional search path.
	// +optional
	// +kubebuilder:default="public"
	ExtraSearchPath *string `json:"extraSearchPath,omitempty"`
}

// ProjectSpec defines the desired state of Project.
type ProjectSpec struct {
	// JWTExpSec defines the JWT expiration time in seconds.
	// +optional
	// +kubebuilder:default=3600
	// +kubebuilder:validation:Minimum=1
	JWTExpSec *int32 `json:"jwtExpSec,omitempty"`

	// PublicURL defines the public URL for the Project.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	PublicURL string `json:"publicUrl"`

	// DatabaseRef references the database resource.
	// +kubebuilder:validation:Required
	DatabaseRef DatabaseRef `json:"databaseRef"`

	// Bootstrap configures one-time database initialization.
	// +optional
	Bootstrap *ProjectBootstrapSpec `json:"bootstrap,omitempty"`

	// PostgREST configures shared defaults for Rest and Studio.
	// +optional
	PostgREST *ProjectPostgRESTSpec `json:"postgrest,omitempty"`
}

// ProjectStatus defines the observed state of Project.
type ProjectStatus struct {
	// Conditions include Ready and its current reconciliation reason.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// BootstrapTarget identifies the database last bootstrapped by this Project.
	// +optional
	BootstrapTarget string `json:"bootstrapTarget,omitempty"`

	// JWTSyncHash is the hash of the JWT configuration last successfully applied by the sync job.
	// +optional
	JWTSyncHash string `json:"jwtSyncHash,omitempty"`

	// PasswordSyncHash is the hash of the password configuration last successfully applied by the sync job.
	// +optional
	PasswordSyncHash string `json:"passwordSyncHash,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=projects,scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Project is the Schema for the projects API.
type Project struct {
	metav1.TypeMeta `json:",inline"`

	// Metadata is the standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// Spec defines the desired state of Project.
	// +required
	Spec ProjectSpec `json:"spec"`

	// Status defines the observed state of Project.
	// +optional
	Status ProjectStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ProjectList contains a list of Project.
type ProjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Project `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Project{}, &ProjectList{})
}

func (c *Project) GetConditions() *[]metav1.Condition { return &c.Status.Conditions }
