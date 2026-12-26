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
	"strings"
)

const (
	OperatorNamespace = operator
	ProjectNamespace  = project
	managerDeployment = "deployment/" + operator + "-controller-manager"
)

func kubectl(ctx context.Context, config Config, args ...string) (string, error) {
	flags := []string{"--kubeconfig", config.Kubeconfig, "--context", "kind-" + config.Cluster, "--request-timeout=30s"}
	return run(ctx, config, config.Kubectl, append(flags, args...)...)
}

// DeleteNamespace waits for Kubernetes to remove the given namespace.
func DeleteNamespace(ctx context.Context, config Config, namespace string) error {
	_, err := kubectl(ctx, config, "delete", "namespace", namespace,
		"--ignore-not-found", "--wait", "--timeout=5m", "--request-timeout=5m")
	return err
}

// ListCRDs returns the names of the installed Supabase CRDs.
func ListCRDs(ctx context.Context, config Config) ([]string, error) {
	out, err := kubectl(ctx, config, "get", "crds", "-o",
		`jsonpath={range .items[?(@.spec.group=="core.supabase.io")]}{.metadata.name}{"\n"}{end}`)
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// WaitForCRDs waits for the given CRDs to be established.
func WaitForCRDs(ctx context.Context, config Config, crds []string) error {
	args := make([]string, 0, 3+len(crds))
	args = append(args, "wait", "--for=condition=Established", "--timeout=2m")
	for _, name := range crds {
		args = append(args, "crd/"+name)
	}
	_, err := kubectl(ctx, config, args...)
	return err
}

// WaitForOperatorRollout waits for the manager Deployment to finish rolling out.
func WaitForOperatorRollout(ctx context.Context, config Config) error {
	_, err := kubectl(ctx, config, "rollout", "status", managerDeployment, "--namespace", OperatorNamespace,
		"--timeout=5m", "--request-timeout=5m")
	return err
}

// GetOperatorImage returns the manager container image configured on the Deployment.
func GetOperatorImage(ctx context.Context, config Config) (string, error) {
	return kubectl(ctx, config, "get", managerDeployment, "--namespace", OperatorNamespace, "-o",
		`jsonpath={.spec.template.spec.containers[?(@.name=="manager")].image}`)
}

// WaitForWorkloads waits for Deployments, StatefulSets and DaemonSets in the project namespace.
func WaitForWorkloads(ctx context.Context, config Config) error {
	_, err := kubectl(ctx, config, "rollout", "status", "deployment,statefulset,daemonset",
		"--namespace", ProjectNamespace, "--timeout=5m", "--request-timeout=5m")
	return err
}
