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

package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// CustomResource contains the fields used to check resource readiness.
type CustomResource struct {
	Kind     string            `json:"kind"`
	Metadata metav1.ObjectMeta `json:"metadata"`
	Status   struct {
		Conditions []metav1.Condition `json:"conditions"`
	} `json:"status"`
}

// ListCustomResources retrieves the supplied resource types from the project namespace.
func ListCustomResources(ctx context.Context, config Config, crds []string) ([]CustomResource, error) {
	out, err := kubectl(ctx, config, "get", strings.Join(crds, ","), "--namespace", ProjectNamespace, "-o", "json")
	if err != nil {
		return nil, err
	}
	var list struct {
		Items []CustomResource `json:"items"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil, fmt.Errorf("decode CR list: %w", err)
	}
	return list.Items, nil
}

// MissingComponents lists expected kinds with no resource named after the project.
func MissingComponents(resources []CustomResource, expectedKinds []string) []string {
	present := make(map[string]bool, len(resources))
	for _, resource := range resources {
		if resource.Metadata.Name == project {
			present[resource.Kind] = true
		}
	}
	var missing []string
	for _, kind := range expectedKinds {
		if !present[kind] {
			missing = append(missing, kind+"/"+project+" missing")
		}
	}
	sort.Strings(missing)
	return missing
}

// PendingResources lists readiness diagnostics for all CRs, including those created by reconciliation.
func PendingResources(resources []CustomResource) []string {
	var pending []string
	for _, resource := range resources {
		if reason := readinessReason(resource); reason != "" {
			pending = append(pending, fmt.Sprintf("%s/%s: %s", resource.Kind, resource.Metadata.Name, reason))
		}
	}
	sort.Strings(pending)
	return pending
}

func readinessReason(resource CustomResource) string {
	condition := meta.FindStatusCondition(resource.Status.Conditions, "Ready")
	if condition == nil {
		return "Ready condition missing"
	}
	if condition.Status == metav1.ConditionTrue && condition.ObservedGeneration == resource.Metadata.Generation {
		return ""
	}
	return fmt.Sprintf("Ready=%s generation=%d/%d %s: %s", condition.Status,
		condition.ObservedGeneration, resource.Metadata.Generation, condition.Reason, condition.Message)
}
