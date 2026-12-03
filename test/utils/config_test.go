//go:build e2e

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
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Config", func() {
	keys := []string{"KIND", "HELM", "KUBECTL", "CONTAINER_TOOL", "KIND_CLUSTER", "E2E_IMAGE", "E2E_IMAGE_TAG"}
	BeforeEach(func() {
		GinkgoT().Setenv("E2E_KEEP_CLUSTER", "")
		for _, key := range keys {
			GinkgoT().Setenv(key, "")
		}
	})
	It("uses defaults for unset or empty variables", func() {
		Expect(LoadConfig("/tmp/e2e")).To(Equal(Config{
			Kind: "kind", Helm: "helm", Kubectl: "kubectl", ContainerTool: "docker",
			Cluster: "supabase-test-e2e", Image: "supabase-operator", ImageTag: "e2e",
			RepoRoot: "../..", Kubeconfig: "/tmp/e2e/kubeconfig",
		}))
	})
	It("reads executable, cluster and image overrides", func() {
		for _, key := range keys {
			GinkgoT().Setenv(key, key)
		}
		Expect(LoadConfig("/tmp/e2e")).To(Equal(Config{
			Kind: "KIND", Helm: "HELM", Kubectl: "KUBECTL", ContainerTool: "CONTAINER_TOOL",
			Cluster: "KIND_CLUSTER", Image: "E2E_IMAGE", ImageTag: "E2E_IMAGE_TAG",
			RepoRoot: "../..", Kubeconfig: "/tmp/e2e/kubeconfig",
		}))
	})
	DescribeTable("configures cluster retention", func(value string, keep bool) {
		GinkgoT().Setenv("E2E_KEEP_CLUSTER", value)
		Expect(LoadConfig("/tmp/e2e").KeepCluster).To(Equal(keep))
	},
		Entry("disabled by default", "", false),
		Entry("explicitly disabled", "false", false),
		Entry("enabled for debugging", "true", true),
	)
	DescribeTable("formats the image reference", func(image, tag, expected string) {
		config := Config{Image: image, ImageTag: tag}
		Expect(config.ImageWithTag()).To(Equal(expected))
	},
		Entry("default image", "supabase-operator", "e2e", "supabase-operator:e2e"),
		Entry("custom tag", "team/operator", "test-123", "team/operator:test-123"),
		Entry("registry with a port", "registry:5000/team/operator", "dev", "registry:5000/team/operator:dev"),
	)
	Describe("envOrDefault", func() {
		const key = "SUPABASE_E2E_TEST_ENV"

		BeforeEach(func() {
			GinkgoT().Setenv(key, "")
		})

		It("returns the fallback when the variable is absent", func() {
			Expect(os.Unsetenv(key)).To(Succeed())
			Expect(envOrDefault(key, "fallback")).To(Equal("fallback"))
		})

		It("returns the fallback when the variable is empty", func() {
			Expect(envOrDefault(key, "fallback")).To(Equal("fallback"))
		})

		It("returns the value when the variable is populated", func() {
			GinkgoT().Setenv(key, "configured")
			Expect(envOrDefault(key, "fallback")).To(Equal("configured"))
		})
	})
})
