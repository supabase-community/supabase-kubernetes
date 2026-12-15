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
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/supabase-community/supabase-kubernetes/test/utils"
)

func TestE2E(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Supabase Stack E2E")
}

var candidate, previous utils.Config

var _ = BeforeSuite(func(ctx SpecContext) {
	kubeconfig, err := filepath.Abs("../../e2e.kubeconfig")
	Expect(err).NotTo(HaveOccurred())
	candidate = utils.LoadConfig(kubeconfig)

	By("Looking up the latest stable GitHub release")
	release, err := utils.GetLatestRelease(ctx, candidate)
	Expect(err).NotTo(HaveOccurred())
	Expect(release.IsStable()).To(BeTrue(), "Expected a stable operator release, got %+v", release)

	By("Checking out " + release.Tag)
	dir := GinkgoT().TempDir()
	Expect(utils.CloneRelease(ctx, candidate, release.Tag, dir)).To(Succeed())
	previous = candidate.WithRelease(dir, release.Tag)

	for _, config := range []utils.Config{candidate, previous} {
		By("Building operator image " + config.ImageWithTag())
		Expect(utils.BuildOperatorImage(ctx, config)).To(Succeed())

		By("Loading operator image " + config.ImageWithTag() + " into Kind")
		Expect(utils.LoadOperatorImage(ctx, config)).To(Succeed())
	}
}, NodeTimeout(25*time.Minute))
