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

type customResource struct {
	Kind     string            `json:"kind"`
	Metadata metav1.ObjectMeta `json:"metadata"`
	Status   struct {
		Conditions []metav1.Condition `json:"conditions"`
	} `json:"status"`
}

// CheckReady checks all Supabase CRs, including ones created by reconciliation.
func CheckReady(ctx context.Context, config Config) error {
	resources, err := listCustomResources(ctx, config)
	if err != nil {
		return err
	}
	return requireReady(resources)
}

func listCustomResources(ctx context.Context, config Config) ([]customResource, error) {
	types, err := listCRDs(ctx, config)
	if err != nil {
		return nil, err
	}
	out, err := kubectl(ctx, config, "get", strings.Join(types, ","), "--namespace", "supabase-project", "-o", "json")
	if err != nil {
		return nil, err
	}
	var list struct {
		Items []customResource `json:"items"`
	}
	if err = json.Unmarshal([]byte(out), &list); err != nil {
		return nil, fmt.Errorf("decode CR list: %w", err)
	}
	return list.Items, nil
}

func requireReady(resources []customResource) error {
	pending := []string{}
	projectFound := false
	for _, resource := range resources {
		if resource.Kind == "Project" && resource.Metadata.Name == "supabase-project" {
			projectFound = true
		}
		if reason := readinessReason(resource); reason != "" {
			pending = append(pending, fmt.Sprintf("%s/%s: %s", resource.Kind, resource.Metadata.Name, reason))
		}
	}
	if !projectFound {
		pending = append(pending, "Project/supabase-project missing")
	}
	if len(pending) == 0 {
		return nil
	}
	sort.Strings(pending)
	return fmt.Errorf("CRs not ready: %s", strings.Join(pending, "; "))
}

func readinessReason(resource customResource) string {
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
