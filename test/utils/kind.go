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

// CreateCluster creates the isolated Kind cluster.
func CreateCluster(ctx context.Context, config Config) error {
	_, err := run(ctx, config, config.Kind, "create", "cluster", "--name", config.Cluster,
		"--kubeconfig", config.Kubeconfig, "--wait", "5m")
	return err
}

// DeleteCluster removes the Kind cluster used by the suite.
func DeleteCluster(ctx context.Context, config Config) error {
	_, err := run(ctx, config, config.Kind, "delete", "cluster", "--name", config.Cluster,
		"--kubeconfig", config.Kubeconfig)
	return err
}
