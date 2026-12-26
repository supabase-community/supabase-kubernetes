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

var _ = Describe("Helm", func() {
	const clusterFlags = " --kubeconfig /tmp/e2e-config --kube-context kind-supabase-test-e2e"
	var recorder *commandRecorder
	BeforeEach(func() {
		recorder = &commandRecorder{}
		stubCommands(recorder.run)
	})
	It("passes arbitrary Helm arguments through with the cluster flags", func(ctx SpecContext) {
		Expect(helm(ctx, testConfig(), "list", "--all-namespaces")).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{"/repo: helm list --all-namespaces" + clusterFlags}))
	})
	It("installs and waits for the operator", func() {
		Expect(InstallOperator(context.Background(), testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm install supabase-operator charts/supabase-operator --namespace " +
				"supabase-operator --create-namespace --timeout 5m --set crd.keep=false --set-string " +
				"manager.image.repository=supabase-operator --set-string manager.image.tag=e2e --set " +
				"manager.image.pullPolicy=Never --wait" + clusterFlags,
		}))
	})
	It("uninstalls the project release", func(ctx SpecContext) {
		Expect(UninstallProject(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm uninstall supabase-project --namespace supabase-project" +
				" --ignore-not-found --wait --timeout 5m" + clusterFlags,
		}))
	})
	It("uninstalls the operator release", func(ctx SpecContext) {
		Expect(UninstallOperator(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm uninstall supabase-operator --namespace supabase-operator" +
				" --ignore-not-found --wait --timeout 5m" + clusterFlags,
		}))
	})
	It("installs the project", func() {
		Expect(InstallProject(context.Background(), testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm install supabase-project charts/supabase-project --namespace supabase-project " +
				"--create-namespace --timeout 5m" + clusterFlags,
		}))
	})
	It("upgrades the operator with the candidate chart defaults", func(ctx SpecContext) {
		Expect(UpgradeOperator(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm upgrade supabase-operator charts/supabase-operator --namespace " +
				"supabase-operator --reset-values --timeout 5m --set crd.keep=false --set-string " +
				"manager.image.repository=supabase-operator --set-string manager.image.tag=e2e --set " +
				"manager.image.pullPolicy=Never --wait" + clusterFlags,
		}))
	})
	It("upgrades the project with the candidate chart defaults", func(ctx SpecContext) {
		Expect(UpgradeProject(ctx, testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: helm upgrade supabase-project charts/supabase-project --namespace supabase-project " +
				"--reset-values --timeout 5m" + clusterFlags,
		}))
	})
	DescribeTable("returns command failures", func(call func(context.Context, Config) error) {
		recorder.failAt = 1
		err := call(context.Background(), testConfig())
		Expect(err).To(MatchError(errCommandFailed))
		Expect(err.Error()).To(ContainSubstring("diagnostic"))
		Expect(recorder.calls).To(HaveLen(1))
	},
		Entry("InstallOperator", InstallOperator),
		Entry("InstallProject", InstallProject),
		Entry("UpgradeOperator", UpgradeOperator),
		Entry("UpgradeProject", UpgradeProject),
		Entry("UninstallOperator", UninstallOperator),
		Entry("UninstallProject", UninstallProject),
	)
	It("passes the repository and tag separately to Helm", func() {
		config := testConfig()
		config.Image = "registry:5000/team/operator"
		config.ImageTag = "test-123"
		Expect(InstallOperator(context.Background(), config)).To(Succeed())
		Expect(recorder.calls).To(HaveLen(1))
		Expect(recorder.calls[0]).To(ContainSubstring("--set-string manager.image.repository=registry:5000/team/operator"))
		Expect(recorder.calls[0]).To(ContainSubstring("--set-string manager.image.tag=test-123"))
	})
})
