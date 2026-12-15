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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Kubernetes", func() {
	const flags = "/repo: kubectl --kubeconfig /tmp/e2e-config" +
		" --context kind-supabase-test-e2e --request-timeout=30s "
	const manager = "deployment/supabase-operator-controller-manager --namespace supabase-operator"
	crds := []string{"projects.core.supabase.io", "migrations.core.supabase.io"}
	var recorder *commandRecorder
	BeforeEach(func() {
		recorder = &commandRecorder{}
		stubCommands(recorder.run)
	})

	DescribeTable("deletes the specified namespace", func(ctx SpecContext, namespace, expected string) {
		Expect(DeleteNamespace(ctx, testConfig(), namespace)).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			flags + "delete namespace " + expected + " --ignore-not-found --wait --timeout=5m --request-timeout=5m",
		}))
	},
		Entry("project", ProjectNamespace, "supabase-project"),
		Entry("operator", OperatorNamespace, "supabase-operator"),
	)

	DescribeTable("lists installed Supabase CRDs", func(ctx SpecContext, output string, expected []string) {
		recorder.output = output
		names, err := ListCRDs(ctx, testConfig())
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(Equal(expected))
		Expect(recorder.calls).To(Equal([]string{
			flags + `get crds -o jsonpath={range .items[?(@.spec.group=="core.supabase.io")]}{.metadata.name}{"\n"}{end}`,
		}))
	},
		Entry("installed", "projects.core.supabase.io\nmigrations.core.supabase.io\n", crds),
		Entry("none installed", "", []string{}),
	)

	It("waits for the supplied CRDs to become established", func(ctx SpecContext) {
		Expect(WaitForCRDs(ctx, testConfig(), crds)).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			flags + "wait --for=condition=Established --timeout=2m" +
				" crd/projects.core.supabase.io crd/migrations.core.supabase.io",
		}))
	})

	It("waits for the operator rollout", func(ctx SpecContext) {
		Expect(WaitForOperatorRollout(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			flags + "rollout status " + manager + " --timeout=5m --request-timeout=5m",
		}))
	})

	It("returns the configured manager image even when it differs from the build", func(ctx SpecContext) {
		recorder.output = "old:tag"
		image, err := GetOperatorImage(ctx, testConfig())
		Expect(err).NotTo(HaveOccurred())
		Expect(image).To(Equal("old:tag"))
		Expect(recorder.calls).To(Equal([]string{
			flags + "get " + manager + ` -o jsonpath={.spec.template.spec.containers[?(@.name=="manager")].image}`,
		}))
	})

	It("waits for all rollout-capable workloads in the project namespace", func(ctx SpecContext) {
		Expect(WaitForWorkloads(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			flags + "rollout status deployment,statefulset,daemonset --namespace supabase-project " +
				"--timeout=5m --request-timeout=5m",
		}))
	})

	DescribeTable("propagates kubectl failures", func(ctx SpecContext, call func(context.Context, Config) error) {
		recorder.failAt = 1
		err := call(ctx, testConfig())
		Expect(err).To(MatchError(errCommandFailed))
		Expect(err.Error()).To(ContainSubstring("diagnostic"))
		Expect(recorder.calls).To(HaveLen(1))
	},
		Entry("manager rollout", WaitForOperatorRollout),
		Entry("workload rollout", WaitForWorkloads),
		Entry("manager image", func(ctx context.Context, config Config) error {
			_, err := GetOperatorImage(ctx, config)
			return err
		}),
		Entry("listing CRDs", func(ctx context.Context, config Config) error {
			_, err := ListCRDs(ctx, config)
			return err
		}),
		Entry("waiting for CRDs", func(ctx context.Context, config Config) error {
			return WaitForCRDs(ctx, config, crds)
		}),
		Entry("namespace deletion", func(ctx context.Context, config Config) error {
			return DeleteNamespace(ctx, config, ProjectNamespace)
		}),
	)
})
