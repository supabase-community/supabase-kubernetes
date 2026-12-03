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

var _ = Describe("Kubernetes", func() {
	var recorder *commandRecorder
	BeforeEach(func() {
		recorder = &commandRecorder{output: "projects.core.supabase.io\nmigrations.core.supabase.io"}
		stubCommands(recorder.run)
	})
	It("waits for all Supabase CRDs to become established", func() {
		Expect(WaitForCRDs(context.Background(), testConfig())).To(Succeed())
		flags := "/repo: kubectl --kubeconfig /tmp/e2e-config" +
			" --context kind-supabase-test-e2e --request-timeout=30s "
		Expect(recorder.calls).To(Equal([]string{
			flags + `get crds -o jsonpath={range .items[?(@.spec.group=="core.supabase.io")]}{.metadata.name}{"\n"}{end}`,
			flags + "wait --for=condition=Established --timeout=2m" +
				" crd/projects.core.supabase.io crd/migrations.core.supabase.io",
		}))
	})
	It("rejects an empty CRD list", func() {
		recorder.output = ""
		Expect(WaitForCRDs(context.Background(), testConfig())).To(MatchError("no Supabase CRDs found"))
		Expect(recorder.calls).To(HaveLen(1))
	})
	DescribeTable("stops at the failing command", func(failAt int) {
		recorder.failAt = failAt
		Expect(WaitForCRDs(context.Background(), testConfig())).To(MatchError(errCommandFailed))
		Expect(recorder.calls).To(HaveLen(failAt))
	}, Entry("listing CRDs", 1), Entry("waiting for CRDs", 2))
})
