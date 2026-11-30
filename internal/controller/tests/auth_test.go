package tests

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	core "github.com/supabase-community/supabase-kubernetes/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestAuthDatabasePoolOverrides(t *testing.T) {
	ctx, r, p, objects := componentFixture(t)
	auth := objects[0].(*core.Auth)
	deployment := &appsv1.Deployment{}
	check := func(maximum, idle string) {
		t.Helper()
		runComponent(t, ctx, r, auth)
		if err := r.Get(ctx, client.ObjectKey{Namespace: p.Namespace, Name: "custom-auth-auth"}, deployment); err != nil {
			t.Fatal(err)
		}
		expectEnvValue(t, deployment, "GOTRUE_DB_MAX_POOL_SIZE", maximum)
		expectEnvValue(t, deployment, "GOTRUE_DB_MAX_IDLE_POOL_SIZE", idle)
	}
	check("10", "10")
	auth.Spec.Config = []corev1.EnvVar{{Name: "GOTRUE_DB_MAX_POOL_SIZE", Value: "20"}, {Name: "GOTRUE_DB_MAX_IDLE_POOL_SIZE", Value: "5"}}
	if err := r.Update(ctx, auth); err != nil {
		t.Fatal(err)
	}
	check("20", "5")
	auth.Spec.Pod = &corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "auth", Env: []corev1.EnvVar{{Name: "GOTRUE_DB_MAX_IDLE_POOL_SIZE", Value: "0"}}}}}}
	if err := r.Update(ctx, auth); err != nil {
		t.Fatal(err)
	}
	check("20", "0")
}

var _ = Describe("Auth API", func() {
	It("requires a local immutable Project reference and permits zero replicas", func() {
		ns := "schema-" + rand.String(6)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).To(Succeed())
		c := &core.Auth{ObjectMeta: metav1.ObjectMeta{Name: "arbitrary-name", Namespace: ns}}
		Expect(apierrors.IsInvalid(k8sClient.Create(ctx, c))).To(BeTrue())
		c.Spec.ProjectRef = corev1.LocalObjectReference{Name: "missing"}
		zero := int32(0)
		c.Spec.Replicas = &zero
		Expect(k8sClient.Create(ctx, c)).To(Succeed())
		defaults := &core.Auth{ObjectMeta: metav1.ObjectMeta{Name: "defaults", Namespace: ns}, Spec: c.Spec}
		defaults.Spec.Replicas = nil
		Expect(k8sClient.Create(ctx, defaults)).To(Succeed())
		Expect(defaults.Spec.Replicas).NotTo(BeNil())
		Expect(*defaults.Spec.Replicas).To(Equal(int32(1)))

		Expect(apierrors.IsInvalid(k8sClient.Patch(ctx, c, client.RawPatch(types.MergePatchType, []byte(`{"spec":{"projectRef":{"name":"another-project"}}}`))))).To(BeTrue())
	})
})
