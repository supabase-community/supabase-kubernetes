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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("ListCustomResources", func() {
	crds := []string{"projects.core.supabase.io", "migrations.core.supabase.io"}
	var recorder *commandRecorder
	BeforeEach(func() {
		recorder = &commandRecorder{}
		stubCommands(recorder.run)
	})

	It("decodes resources and their conditions in a single query", func(ctx SpecContext) {
		recorder.output = `{"items":[
			{"kind":"Project","metadata":{"name":"supabase-project","generation":2},
			"status":{"conditions":[{"type":"Ready","status":"True","observedGeneration":2}]}},
			{"kind":"Migration","metadata":{"name":"initial"}}
		]}`
		resources, err := ListCustomResources(ctx, testConfig(), crds)
		Expect(err).NotTo(HaveOccurred())
		Expect(recorder.calls).To(Equal([]string{
			"/repo: kubectl --kubeconfig /tmp/e2e-config --context kind-supabase-test-e2e --request-timeout=30s " +
				"get projects.core.supabase.io,migrations.core.supabase.io --namespace supabase-project -o json",
		}))
		Expect(resources).To(HaveLen(2))
		Expect(resources[0].Kind).To(Equal("Project"))
		Expect(resources[0].Metadata.Name).To(Equal("supabase-project"))
		Expect(resources[0].Metadata.Generation).To(Equal(int64(2)))
		Expect(resources[0].Status.Conditions).To(Equal([]metav1.Condition{
			{Type: "Ready", Status: metav1.ConditionTrue, ObservedGeneration: 2},
		}))
		Expect(resources[1].Kind).To(Equal("Migration"))
	})

	It("accepts an empty resource list", func(ctx SpecContext) {
		recorder.output = `{"items":[]}`
		resources, err := ListCustomResources(ctx, testConfig(), crds)
		Expect(err).NotTo(HaveOccurred())
		Expect(resources).To(BeEmpty())
	})

	It("reports invalid JSON", func(ctx SpecContext) {
		recorder.output = "broken"
		_, err := ListCustomResources(ctx, testConfig(), crds)
		Expect(err).To(MatchError(ContainSubstring("decode CR list")))
	})

	It("propagates kubectl failures", func(ctx SpecContext) {
		recorder.failAt = 1
		_, err := ListCustomResources(ctx, testConfig(), crds)
		Expect(err).To(MatchError(errCommandFailed))
		Expect(err.Error()).To(ContainSubstring("diagnostic"))
		Expect(recorder.calls).To(HaveLen(1))
	})
})

var _ = Describe("MissingComponents", func() {
	projectCR := CustomResource{Kind: "Project", Metadata: metav1.ObjectMeta{Name: "supabase-project"}}
	auth := CustomResource{Kind: "Auth", Metadata: metav1.ObjectMeta{Name: "supabase-project"}}
	other := CustomResource{Kind: "Auth", Metadata: metav1.ObjectMeta{Name: "other"}}
	expected := []string{"Project", "Auth"}

	It("accepts all expected components regardless of readiness", func() {
		Expect(MissingComponents([]CustomResource{projectCR, auth, other}, expected)).To(BeEmpty())
	})

	It("requires each kind to have the expected project name", func() {
		Expect(MissingComponents([]CustomResource{projectCR, other}, expected)).To(Equal([]string{
			"Auth/supabase-project missing",
		}))
	})

	It("lists all missing components in sorted order", func() {
		Expect(MissingComponents(nil, expected)).To(Equal([]string{
			"Auth/supabase-project missing", "Project/supabase-project missing",
		}))
	})
})

var _ = Describe("PendingResources", func() {
	resource := func(kind string, status metav1.ConditionStatus, generation int64) CustomResource {
		cr := CustomResource{Kind: kind, Metadata: metav1.ObjectMeta{Name: "supabase-project", Generation: 2}}
		cr.Status.Conditions = []metav1.Condition{
			{Type: "Other", Status: metav1.ConditionTrue},
			{Type: "Ready", Status: status, ObservedGeneration: generation, Reason: "Reconciling", Message: "waiting"},
		}
		return cr
	}

	It("accepts current Ready conditions including reconciled resources", func() {
		Expect(PendingResources([]CustomResource{
			resource("Project", metav1.ConditionTrue, 2),
			resource("Migration", metav1.ConditionTrue, 2),
		})).To(BeEmpty())
	})

	It("reports a missing Ready condition", func() {
		cr := CustomResource{Kind: "Project", Metadata: metav1.ObjectMeta{Name: "supabase-project"}}
		Expect(PendingResources([]CustomResource{cr})).To(Equal([]string{
			"Project/supabase-project: Ready condition missing",
		}))
	})

	DescribeTable("reports stale or non-true conditions",
		func(status metav1.ConditionStatus, generation int64, reason string) {
			cr := resource("Project", status, generation)
			Expect(PendingResources([]CustomResource{cr})).To(Equal([]string{"Project/supabase-project: " + reason}))
		},
		Entry("stale", metav1.ConditionTrue, int64(1), "Ready=True generation=1/2 Reconciling: waiting"),
		Entry("false", metav1.ConditionFalse, int64(2), "Ready=False generation=2/2 Reconciling: waiting"),
		Entry("unknown", metav1.ConditionUnknown, int64(2), "Ready=Unknown generation=2/2 Reconciling: waiting"),
	)

	It("reports all pending resources including migrations in sorted order", func() {
		pending := PendingResources([]CustomResource{
			resource("Project", metav1.ConditionFalse, 2),
			resource("Migration", metav1.ConditionFalse, 2),
		})
		Expect(pending).To(HaveExactElements(
			HavePrefix("Migration/supabase-project: Ready=False"),
			HavePrefix("Project/supabase-project: Ready=False"),
		))
	})
})
