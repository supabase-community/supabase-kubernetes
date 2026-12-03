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

import "context"

// InstallOperator installs the operator chart and waits for its Deployment.
func InstallOperator(ctx context.Context, config Config) error {
	return installChart(ctx, config, "supabase-operator",
		"--set-string", "manager.image.repository="+config.Image,
		"--set-string", "manager.image.tag="+config.ImageTag,
		"--set", "manager.image.pullPolicy=Never", "--wait")
}

// InstallProject installs the project chart with its default components.
func InstallProject(ctx context.Context, config Config) error {
	return installChart(ctx, config, "supabase-project")
}

func installChart(ctx context.Context, config Config, release string, extra ...string) error {
	args := []string{"install", release, "charts/" + release,
		"--namespace", release, "--create-namespace",
		"--kubeconfig", config.Kubeconfig, "--kube-context", "kind-" + config.Cluster, "--timeout", "5m"}
	_, err := run(ctx, config, config.Helm, append(args, extra...)...)
	return err
}
