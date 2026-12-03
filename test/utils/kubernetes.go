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
	"fmt"
	"strings"
)

func kubectl(ctx context.Context, config Config, args ...string) (string, error) {
	flags := []string{"--kubeconfig", config.Kubeconfig, "--context", "kind-" + config.Cluster, "--request-timeout=30s"}
	return run(ctx, config, config.Kubectl, append(flags, args...)...)
}

func listCRDs(ctx context.Context, config Config) ([]string, error) {
	out, err := kubectl(ctx, config, "get", "crds", "-o",
		`jsonpath={range .items[?(@.spec.group=="core.supabase.io")]}{.metadata.name}{"\n"}{end}`)
	if err != nil {
		return nil, err
	}
	resources := strings.Fields(out)
	if len(resources) == 0 {
		return nil, fmt.Errorf("no Supabase CRDs found")
	}
	return resources, nil
}

// WaitForCRDs waits for every Supabase CRD to be established before creating a project.
func WaitForCRDs(ctx context.Context, config Config) error {
	resources, err := listCRDs(ctx, config)
	if err != nil {
		return err
	}
	args := []string{"wait", "--for=condition=Established", "--timeout=2m"}
	for _, resource := range resources {
		args = append(args, "crd/"+resource)
	}
	_, err = kubectl(ctx, config, args...)
	return err
}
