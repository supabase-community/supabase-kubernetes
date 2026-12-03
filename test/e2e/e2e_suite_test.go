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
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/supabase-community/supabase-kubernetes/test/utils"
)

var config utils.Config

func TestE2E(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "E2E Suite")
}

var _ = BeforeSuite(func(ctx SpecContext) {
	config = utils.LoadConfig(GinkgoT().TempDir())
	By("Building the operator image")
	Expect(utils.BuildOperatorImage(ctx, config)).To(Succeed())
	By("Creating the isolated Kind cluster")
	Expect(utils.CreateCluster(ctx, config)).To(Succeed())
	By("Loading the operator image into Kind")
	Expect(utils.LoadOperatorImage(ctx, config)).To(Succeed())
	By("Installing the operator chart")
	Expect(utils.InstallOperator(ctx, config)).To(Succeed())
	By("Waiting for Supabase CRDs")
	Expect(utils.WaitForCRDs(ctx, config)).To(Succeed())
	By("Installing the project chart")
	Expect(utils.InstallProject(ctx, config)).To(Succeed())
}, NodeTimeout(20*time.Minute))

var _ = AfterSuite(func(ctx SpecContext) {
	if config.KeepCluster {
		By("Keeping Kind cluster " + config.Cluster + " for debugging")
		return
	}
	Expect(utils.DeleteCluster(ctx, config)).To(Succeed())
}, NodeTimeout(5*time.Minute))

var _ = Describe("Supabase stack", func() {
	It("waits for every created custom resource to become Ready", func(ctx SpecContext) {
		Eventually(func() error { return utils.CheckReady(ctx, config) }).
			WithContext(ctx).WithTimeout(15 * time.Minute).WithPolling(5 * time.Second).Should(Succeed())
	}, NodeTimeout(16*time.Minute))
})
