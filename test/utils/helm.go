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

const (
	operator = "supabase-operator"
	project  = "supabase-project"
)

// InstallOperator installs the operator chart and waits for its Deployment.
func InstallOperator(ctx context.Context, config Config) error {
	return helm(ctx, config, "install", operator, "charts/"+operator,
		"--namespace", OperatorNamespace, "--create-namespace", "--timeout", "5m",
		"--set", "crd.keep=false",
		"--set-string", "manager.image.repository="+config.Image,
		"--set-string", "manager.image.tag="+config.ImageTag,
		"--set", "manager.image.pullPolicy=Never", "--wait")
}

// InstallProject installs the project chart with its default components.
func InstallProject(ctx context.Context, config Config) error {
	return helm(ctx, config, "install", project, "charts/"+project,
		"--namespace", ProjectNamespace, "--create-namespace", "--timeout", "5m")
}

// UpgradeOperator upgrades the installed chart, including the templated CRDs.
func UpgradeOperator(ctx context.Context, config Config) error {
	return helm(ctx, config, "upgrade", operator, "charts/"+operator,
		"--namespace", OperatorNamespace, "--reset-values", "--timeout", "5m",
		"--set", "crd.keep=false",
		"--set-string", "manager.image.repository="+config.Image,
		"--set-string", "manager.image.tag="+config.ImageTag,
		"--set", "manager.image.pullPolicy=Never", "--wait")
}

// UpgradeProject upgrades the existing project with the new chart defaults.
func UpgradeProject(ctx context.Context, config Config) error {
	return helm(ctx, config, "upgrade", project, "charts/"+project,
		"--namespace", ProjectNamespace, "--reset-values", "--timeout", "5m")
}

// UninstallProject uninstalls the project Helm release.
func UninstallProject(ctx context.Context, config Config) error {
	return helm(ctx, config, "uninstall", project, "--namespace", ProjectNamespace,
		"--ignore-not-found", "--wait", "--timeout", "5m")
}

// UninstallOperator uninstalls the operator Helm release.
func UninstallOperator(ctx context.Context, config Config) error {
	return helm(ctx, config, "uninstall", operator, "--namespace", OperatorNamespace,
		"--ignore-not-found", "--wait", "--timeout", "5m")
}

func helm(ctx context.Context, config Config, args ...string) error {
	args = append(args, "--kubeconfig", config.Kubeconfig, "--kube-context", "kind-"+config.Cluster)
	_, err := run(ctx, config, config.Helm, args...)
	return err
}
