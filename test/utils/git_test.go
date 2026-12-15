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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Release checkout", func() {
	Describe("GetLatestRelease", func() {
		var recorder *commandRecorder
		BeforeEach(func() {
			recorder = &commandRecorder{}
			stubCommands(recorder.run)
		})

		It("returns GitHub release metadata without filtering the release", func(ctx SpecContext) {
			recorder.output = `{"tag_name":"v1.2.3","prerelease":true,"draft":true}`
			release, err := GetLatestRelease(ctx, testConfig())
			Expect(err).NotTo(HaveOccurred())
			Expect(release).To(Equal(Release{Tag: "v1.2.3", Prerelease: true, Draft: true}))
			Expect(recorder.calls).To(Equal([]string{
				"/repo: curl --fail --silent --show-error --max-time 30 " +
					"https://api.github.com/repos/supabase-community/supabase-kubernetes/releases/latest",
			}))
		})

		It("reports invalid JSON", func(ctx SpecContext) {
			recorder.output = "broken"
			_, err := GetLatestRelease(ctx, testConfig())
			Expect(err).To(MatchError(ContainSubstring("decode latest GitHub release")))
		})

		It("propagates lookup failures", func(ctx SpecContext) {
			recorder.failAt = 1
			_, err := GetLatestRelease(ctx, testConfig())
			Expect(err).To(MatchError(errCommandFailed))
		})
	})

	DescribeTable("identifies stable releases", func(release Release, stable bool) {
		Expect(release.IsStable()).To(Equal(stable))
	},
		Entry("stable", Release{Tag: "v1.2.3"}, true),
		Entry("draft", Release{Tag: "v1.2.3", Draft: true}, false),
		Entry("prerelease", Release{Tag: "v1.2.3", Prerelease: true}, false),
		Entry("chart release", Release{Tag: "supabase-project-1.2.3"}, false),
		Entry("release candidate", Release{Tag: "v1.2.3-rc.1"}, false),
		Entry("missing tag", Release{}, false),
	)

	It("clones the requested tag into the release directory", func(ctx SpecContext) {
		recorder := &commandRecorder{}
		stubCommands(recorder.run)
		Expect(CloneRelease(ctx, testConfig(), "v1.2.3", "/release")).To(Succeed())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: git clone --depth=1 --branch v1.2.3 https://github.com/supabase-community/supabase-kubernetes.git /release",
		}))
	})

	It("propagates clone failures", func(ctx SpecContext) {
		recorder := &commandRecorder{failAt: 1}
		stubCommands(recorder.run)
		Expect(CloneRelease(ctx, testConfig(), "v1.2.3", "/release")).To(MatchError(errCommandFailed))
	})
})
