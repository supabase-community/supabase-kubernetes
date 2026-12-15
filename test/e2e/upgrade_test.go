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

package e2e

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/supabase-community/supabase-kubernetes/test/utils"
)

var _ = Describe("Supabase stack after upgrading from the latest stable release", Ordered, func() {
	BeforeAll(func(ctx SpecContext) {
		expectedKinds := []string{
			"Project", "SingleDatabase", "Rest", "Auth", "Meta", "Realtime",
			"Storage", "Studio", "Envoy", "EdgeRuntime", "Supavisor",
		}

		By("Installing the operator with " + previous.ImageWithTag())
		Expect(utils.InstallOperator(ctx, previous)).To(Succeed())

		By("Waiting for the operator rollout")
		Expect(utils.WaitForOperatorRollout(ctx, previous)).To(Succeed())

		By("Checking the operator image")
		image, err := utils.GetOperatorImage(ctx, previous)
		Expect(err).NotTo(HaveOccurred())
		Expect(image).To(Equal(previous.ImageWithTag()))

		By("Checking the installed Supabase CRDs")
		crds, err := utils.ListCRDs(ctx, previous)
		Expect(err).NotTo(HaveOccurred())
		Expect(crds).NotTo(BeEmpty())

		By("Waiting for the Supabase CRDs to be established")
		Expect(utils.WaitForCRDs(ctx, previous, crds)).To(Succeed())

		By("Installing the project with chart defaults")
		Expect(utils.InstallProject(ctx, previous)).To(Succeed())

		By("Waiting for the default components and all Supabase resources to be ready")
		Eventually(func(g Gomega) {
			resources, err := utils.ListCustomResources(ctx, previous, crds)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(utils.MissingComponents(resources, expectedKinds)).To(BeEmpty())
			g.Expect(utils.PendingResources(resources)).To(BeEmpty())
		}).WithContext(ctx).WithTimeout(20 * time.Minute).WithPolling(5 * time.Second).Should(Succeed())

		By("Waiting for project workloads to finish rolling out")
		Expect(utils.WaitForWorkloads(ctx, previous)).To(Succeed())

		By("Upgrading the operator and CRDs to " + candidate.ImageWithTag())
		Expect(utils.UpgradeOperator(ctx, candidate)).To(Succeed())

		By("Waiting for the operator rollout")
		Expect(utils.WaitForOperatorRollout(ctx, candidate)).To(Succeed())

		By("Checking the operator image")
		image, err = utils.GetOperatorImage(ctx, candidate)
		Expect(err).NotTo(HaveOccurred())
		Expect(image).To(Equal(candidate.ImageWithTag()))

		By("Checking the installed Supabase CRDs")
		crds, err = utils.ListCRDs(ctx, candidate)
		Expect(err).NotTo(HaveOccurred())
		Expect(crds).NotTo(BeEmpty())

		By("Waiting for the Supabase CRDs to be established")
		Expect(utils.WaitForCRDs(ctx, candidate, crds)).To(Succeed())

		By("Waiting for the default components and all Supabase resources to be ready")
		Eventually(func(g Gomega) {
			resources, err := utils.ListCustomResources(ctx, candidate, crds)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(utils.MissingComponents(resources, expectedKinds)).To(BeEmpty())
			g.Expect(utils.PendingResources(resources)).To(BeEmpty())
		}).WithContext(ctx).WithTimeout(20 * time.Minute).WithPolling(5 * time.Second).Should(Succeed())

		By("Waiting for project workloads to finish rolling out")
		Expect(utils.WaitForWorkloads(ctx, candidate)).To(Succeed())

		By("Upgrading the existing project to the candidate chart defaults")
		Expect(utils.UpgradeProject(ctx, candidate)).To(Succeed())

		By("Waiting for the default components and all Supabase resources to be ready")
		Eventually(func(g Gomega) {
			resources, err := utils.ListCustomResources(ctx, candidate, crds)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(utils.MissingComponents(resources, expectedKinds)).To(BeEmpty())
			g.Expect(utils.PendingResources(resources)).To(BeEmpty())
		}).WithContext(ctx).WithTimeout(20 * time.Minute).WithPolling(5 * time.Second).Should(Succeed())

		By("Waiting for project workloads to finish rolling out")
		Expect(utils.WaitForWorkloads(ctx, candidate)).To(Succeed())
	}, NodeTimeout(30*time.Minute))

	It("keeps the default stack ready after the upgrade", func() {
		// BeforeAll verifies readiness after both the operator and project upgrades.
	})

	AfterAll(func(ctx SpecContext) {
		By("Uninstalling the project while the operator is running")
		Expect(utils.UninstallProject(ctx, candidate)).To(Succeed())

		By("Deleting the project namespace")
		Expect(utils.DeleteNamespace(ctx, candidate, utils.ProjectNamespace)).To(Succeed())

		By("Uninstalling the operator")
		Expect(utils.UninstallOperator(ctx, candidate)).To(Succeed())

		By("Deleting the operator namespace")
		Expect(utils.DeleteNamespace(ctx, candidate, utils.OperatorNamespace)).To(Succeed())

		By("Checking that all Supabase CRDs have been removed")
		Eventually(func(g Gomega) {
			crds, err := utils.ListCRDs(ctx, candidate)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(crds).To(BeEmpty())
		}).WithContext(ctx).WithTimeout(time.Minute).WithPolling(5 * time.Second).Should(Succeed())
	}, NodeTimeout(22*time.Minute))
})
