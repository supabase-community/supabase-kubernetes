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

import "os"

// Config holds executable paths and the identity of the isolated stack.
type Config struct {
	Kind, Helm, Kubectl, ContainerTool string
	Cluster, Image, ImageTag           string
	RepoRoot, Kubeconfig               string
}

// LoadConfig reads the shared E2E settings and uses a dedicated kubeconfig.
func LoadConfig(kubeconfig string) Config {
	return Config{
		RepoRoot:      "../..",
		Kubeconfig:    kubeconfig,
		Kind:          envOrDefault("KIND", "kind"),
		Helm:          envOrDefault("HELM", "helm"),
		Kubectl:       envOrDefault("KUBECTL", "kubectl"),
		ContainerTool: envOrDefault("CONTAINER_TOOL", "docker"),
		Cluster:       envOrDefault("KIND_CLUSTER", "supabase-test-e2e"),
		Image:         envOrDefault("E2E_IMAGE", "supabase-operator"),
		ImageTag:      envOrDefault("E2E_IMAGE_TAG", "e2e"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// ImageWithTag returns the image reference used by Docker and Kind.
func (c Config) ImageWithTag() string {
	return c.Image + ":" + c.ImageTag
}

// WithRelease returns a build configuration for a release on the same cluster.
func (c Config) WithRelease(dir, tag string) Config {
	c.RepoRoot = dir
	c.ImageTag += "-" + tag
	return c
}
