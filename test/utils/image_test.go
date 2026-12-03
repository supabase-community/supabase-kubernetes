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
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Image", func() {
	var recorder *commandRecorder
	BeforeEach(func() {
		recorder = &commandRecorder{}
		stubCommands(recorder.run)
	})
	It("builds the operator image", func() {
		Expect(BuildOperatorImage(context.Background(), testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: docker build -t supabase-operator:e2e .",
		}))
	})
	It("loads the image into Kind", func() {
		Expect(LoadOperatorImage(context.Background(), testConfig())).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: kind load docker-image supabase-operator:e2e --name supabase-test-e2e",
		}))
	})
	DescribeTable("returns command failures", func(call func(context.Context, Config) error) {
		recorder.failAt = 1
		err := call(context.Background(), testConfig())
		Expect(err).To(MatchError(errCommandFailed))
		Expect(err.Error()).To(ContainSubstring("diagnostic"))
		Expect(recorder.calls).To(HaveLen(1))
	},
		Entry("BuildOperatorImage", BuildOperatorImage),
		Entry("LoadOperatorImage", LoadOperatorImage),
	)
	DescribeTable("uses the configured image and tag", func(call func(context.Context, Config) error) {
		config := testConfig()
		config.Image = "registry:5000/team/operator"
		config.ImageTag = "test-123"
		Expect(call(context.Background(), config)).To(Succeed())
		Expect(recorder.calls).To(HaveLen(1))
		Expect(recorder.calls[0]).To(ContainSubstring("registry:5000/team/operator:test-123"))
	}, Entry("build", BuildOperatorImage), Entry("load", LoadOperatorImage))
})
