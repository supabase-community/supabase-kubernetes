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
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Readiness", func() {
	cr := func(kind, status string, generation int) string {
		return fmt.Sprintf(`{
 "kind":%q,
 "metadata":{"name":"supabase-project","generation":2},
 "status":{"conditions":[
 {"type":"Other","status":"True"},
 {"type":"Ready","status":%q,"observedGeneration":%d,"reason":"Reconciling","message":"waiting"}
 ]}}`, kind, status, generation)
	}
	DescribeTable("checks the current CR conditions", func(data string, pending string) {
		calls := 0
		stubCommands(func(context.Context, string, string, ...string) (string, error) {
			calls++
			if calls == 1 {
				return "projects.core.supabase.io migrations.core.supabase.io", nil
			}
			return data, nil
		})
		err := CheckReady(context.Background(), testConfig())
		if pending == "" {
			Expect(err).NotTo(HaveOccurred())
		} else {
			Expect(err).To(MatchError(ContainSubstring(pending)))
		}
	},
		Entry("all ready", `{"items":[`+cr("Project", "True", 2)+`,`+cr("Migration", "True", 2)+`]}`, ""),
		Entry("false", `{"items":[`+cr("Project", "False", 2)+`]}`, "Ready=False"),
		Entry("unknown", `{"items":[`+cr("Project", "Unknown", 2)+`]}`, "Ready=Unknown"),
		Entry("stale", `{"items":[`+cr("Project", "True", 1)+`]}`, "generation=1/2"),
		Entry("missing condition", `{"items":[{"kind":"Project","metadata":{"name":"supabase-project"}}]}`,
			"Ready condition missing"),
		Entry("empty", `{"items":[]}`, "Project/supabase-project missing"),
		Entry("missing project", `{"items":[`+cr("Migration", "True", 2)+`]}`, "Project/supabase-project missing"),
		Entry("pending migration", `{"items":[`+cr("Project", "True", 2)+`,`+cr("Migration", "False", 2)+`]}`,
			"Migration/supabase-project: Ready=False"),
		Entry("invalid JSON", "broken", "decode CR list"),
	)
	DescribeTable("propagates command failures", func(failAt int) {
		recorder := &commandRecorder{output: "projects.core.supabase.io", failAt: failAt}
		stubCommands(recorder.run)
		Expect(CheckReady(context.Background(), testConfig())).To(MatchError(errCommandFailed))
		Expect(recorder.calls).To(HaveLen(failAt))
	}, Entry("listing CRDs", 1), Entry("listing CRs", 2))
	It("rejects missing CRDs", func() {
		recorder := &commandRecorder{}
		stubCommands(recorder.run)
		Expect(CheckReady(context.Background(), testConfig())).To(MatchError("no Supabase CRDs found"))
	})
})
