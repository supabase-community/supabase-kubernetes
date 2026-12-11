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

package tests

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/rand"

	supabasev1alpha1 "github.com/supabase-community/supabase-kubernetes/api/v1alpha1"
	"github.com/supabase-community/supabase-kubernetes/internal/defaults/singledatabase"
	"github.com/supabase-community/supabase-kubernetes/internal/reconciler"
)

var _ = Describe("SingleDatabase Controller", func() {
	const (
		defaultTimeout = 15 * time.Second
		defaultPolling = 150 * time.Millisecond
	)

	var ns string

	BeforeEach(func() {
		ns = "sdb-test-" + rand.String(6)
		Expect(k8sClient.Create(ctx, &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{Name: ns},
		})).To(Succeed())
	})

	newSingleDatabase := func(name string) *supabasev1alpha1.SingleDatabase {
		return &supabasev1alpha1.SingleDatabase{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: ns,
			},
			Spec: supabasev1alpha1.SingleDatabaseSpec{},
		}
	}

	markStatefulSetReady := func(name string) {
		Eventually(func(g Gomega) {
			sts := &appsv1.StatefulSet{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, sts)).To(Succeed())
			replicas := int32(1)
			if sts.Spec.Replicas != nil {
				replicas = *sts.Spec.Replicas
			}
			sts.Status.ReadyReplicas = replicas
			sts.Status.Replicas = replicas
			sts.Status.AvailableReplicas = replicas
			sts.Status.ObservedGeneration = sts.Generation
			g.Expect(k8sClient.Status().Update(ctx, sts)).To(Succeed())
		}, defaultTimeout, defaultPolling).Should(Succeed())
	}

	Context("when a SingleDatabase is created", func() {
		It("creates Secret, PVC, Service and StatefulSet with controller ownerRefs", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())

			secretKey := types.NamespacedName{Name: singledatabase.PostgresSecretName(db), Namespace: ns}
			pvcKey := types.NamespacedName{Name: singledatabase.PostgresPVCName(db), Namespace: ns}
			svcKey := types.NamespacedName{Name: singledatabase.PostgresServiceName(db), Namespace: ns}
			stsKey := types.NamespacedName{Name: singledatabase.PostgresStatefulSetName(db), Namespace: ns}

			Eventually(func(g Gomega) {
				secret := &corev1.Secret{}
				g.Expect(k8sClient.Get(ctx, secretKey, secret)).To(Succeed())
				g.Expect(secret.Data).To(HaveKey(singledatabase.DefaultSecretKeyPassword))
				g.Expect(secret.OwnerReferences).To(HaveLen(1))
				g.Expect(secret.OwnerReferences[0].Kind).To(Equal("SingleDatabase"))

				pvc := &corev1.PersistentVolumeClaim{}
				g.Expect(k8sClient.Get(ctx, pvcKey, pvc)).To(Succeed())
				g.Expect(pvc.Spec.AccessModes).To(ContainElement(corev1.ReadWriteOnce))
				g.Expect(pvc.Spec.Resources.Requests.Storage().Cmp(resource.MustParse("1Gi"))).To(Equal(0))

				svc := &corev1.Service{}
				g.Expect(k8sClient.Get(ctx, svcKey, svc)).To(Succeed())
				g.Expect(svc.OwnerReferences).To(HaveLen(1))
				g.Expect(svc.OwnerReferences[0].Kind).To(Equal("SingleDatabase"))

				sts := &appsv1.StatefulSet{}
				g.Expect(k8sClient.Get(ctx, stsKey, sts)).To(Succeed())
				g.Expect(sts.OwnerReferences).To(HaveLen(1))
				g.Expect(sts.OwnerReferences[0].Kind).To(Equal("SingleDatabase"))
				g.Expect(sts.Spec.Template.Spec.Containers).To(HaveLen(1))

				// Init containers: init-pgsodium before password-sync
				g.Expect(sts.Spec.Template.Spec.InitContainers).To(HaveLen(2))
				g.Expect(sts.Spec.Template.Spec.InitContainers[0].Name).To(Equal("init-pgsodium"))
				g.Expect(sts.Spec.Template.Spec.InitContainers[1].Name).To(Equal("password-sync"))

				// Main postgres container mounts both data and custom subPaths
				mainMounts := sts.Spec.Template.Spec.Containers[0].VolumeMounts
				g.Expect(mainMounts).To(ContainElements(
					corev1.VolumeMount{
						Name:      "postgres-data",
						MountPath: singledatabase.PostgresDataMountPath,
						SubPath:   singledatabase.PostgresDataSubPath,
					},
					corev1.VolumeMount{
						Name:      "postgres-data",
						MountPath: singledatabase.PostgresCustomMountPath,
						SubPath:   singledatabase.PostgresCustomSubPath,
					},
				))

				// init-pgsodium mounts only the custom subPath in /mnt/pgsodium
				pgsodiumMounts := sts.Spec.Template.Spec.InitContainers[0].VolumeMounts
				g.Expect(pgsodiumMounts).To(ConsistOf(corev1.VolumeMount{
					Name:      "postgres-data",
					MountPath: "/mnt/pgsodium",
					SubPath:   singledatabase.PostgresCustomSubPath,
				}))
			}, defaultTimeout, defaultPolling).Should(Succeed())
		})

		It("reports Ready=False with reason StatefulSetNotReady before the StatefulSet pods come up", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())

			Eventually(func(g Gomega) {
				got := &supabasev1alpha1.SingleDatabase{}
				g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: db.Name, Namespace: ns}, got)).To(Succeed())
				cond := meta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionTypeReady)
				g.Expect(cond).NotTo(BeNil())
				g.Expect(cond.Status).To(Equal(metav1.ConditionFalse))
				g.Expect(cond.Reason).To(Equal("StatefulSetNotReady"))
			}, defaultTimeout, defaultPolling).Should(Succeed())
		})

		It("reports Ready=True and populates ResolvedDatabase once the StatefulSet is ready", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())

			markStatefulSetReady(singledatabase.PostgresStatefulSetName(db))

			Eventually(func(g Gomega) {
				got := &supabasev1alpha1.SingleDatabase{}
				g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: db.Name, Namespace: ns}, got)).To(Succeed())

				g.Expect(meta.IsStatusConditionTrue(got.Status.Conditions, reconciler.ConditionTypeReady)).To(BeTrue())
				g.Expect(got.Status.ResolvedDatabase).NotTo(BeNil())
				g.Expect(got.Status.ResolvedDatabase.Host).To(Equal(singledatabase.PostgresServiceHost(db)))
				g.Expect(got.Status.ResolvedDatabase.Port).To(Equal(singledatabase.DefaultPostgresPort))
				g.Expect(got.Status.ResolvedDatabase.DBName).To(Equal(singledatabase.DefaultPostgresDatabase))
				g.Expect(got.Status.ResolvedDatabase.User).To(Equal(singledatabase.DefaultPostgresUser))
				g.Expect(got.Status.ResolvedDatabase.PasswordRef.Name).To(Equal(singledatabase.PostgresSecretName(db)))
				g.Expect(got.Status.ResolvedDatabase.PasswordRef.Key).To(Equal(singledatabase.DefaultSecretKeyPassword))
			}, defaultTimeout, defaultPolling).Should(Succeed())
		})
	})

	Context("when the SingleDatabase spec is updated", func() {
		It("propagates pod template changes to the StatefulSet", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())

			stsKey := types.NamespacedName{Name: singledatabase.PostgresStatefulSetName(db), Namespace: ns}
			Eventually(func() error {
				return k8sClient.Get(ctx, stsKey, &appsv1.StatefulSet{})
			}, defaultTimeout, defaultPolling).Should(Succeed())

			Eventually(func(g Gomega) {
				got := &supabasev1alpha1.SingleDatabase{}
				g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: db.Name, Namespace: ns}, got)).To(Succeed())
				got.Spec.Pod = &corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"custom-label": "applied"}}}
				g.Expect(k8sClient.Update(ctx, got)).To(Succeed())
			}, defaultTimeout, defaultPolling).Should(Succeed())

			Eventually(func(g Gomega) {
				sts := &appsv1.StatefulSet{}
				g.Expect(k8sClient.Get(ctx, stsKey, sts)).To(Succeed())
				g.Expect(sts.Spec.Template.Labels).To(HaveKeyWithValue("custom-label", "applied"))
			}, defaultTimeout, defaultPolling).Should(Succeed())
		})
	})
	Context("when spec.replicas is set", func() {
		It("defaults to one replica and accepts only zero or one", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())
			Expect(db.Spec.Replicas).To(HaveValue(Equal(int32(1))))

			for _, invalid := range []int32{-1, 2} {
				bad := newSingleDatabase("pg-invalid")
				bad.Spec.Replicas = &invalid
				Expect(apierrors.IsInvalid(k8sClient.Create(ctx, bad))).To(BeTrue(), "replicas=%d", invalid)
			}
		})

		It("scales the StatefulSet to zero and back while keeping the PVC", func() {
			db := newSingleDatabase("pg")
			Expect(k8sClient.Create(ctx, db)).To(Succeed())

			dbKey := types.NamespacedName{Name: db.Name, Namespace: ns}
			stsKey := types.NamespacedName{Name: singledatabase.PostgresStatefulSetName(db), Namespace: ns}
			pvcKey := types.NamespacedName{Name: singledatabase.PostgresPVCName(db), Namespace: ns}
			setReplicas := func(n int32) {
				Eventually(func(g Gomega) {
					got := &supabasev1alpha1.SingleDatabase{}
					g.Expect(k8sClient.Get(ctx, dbKey, got)).To(Succeed())
					got.Spec.Replicas = &n
					g.Expect(k8sClient.Update(ctx, got)).To(Succeed())
				}, defaultTimeout, defaultPolling).Should(Succeed())
			}
			expectStatefulSetReplicas := func(n int32) {
				Eventually(func(g Gomega) {
					sts := &appsv1.StatefulSet{}
					g.Expect(k8sClient.Get(ctx, stsKey, sts)).To(Succeed())
					g.Expect(sts.Spec.Replicas).To(HaveValue(Equal(n)))
				}, defaultTimeout, defaultPolling).Should(Succeed())
			}

			expectStatefulSetReplicas(1)
			markStatefulSetReady(stsKey.Name)

			setReplicas(0)
			expectStatefulSetReplicas(0)
			markStatefulSetReady(stsKey.Name)
			Eventually(func(g Gomega) {
				got := &supabasev1alpha1.SingleDatabase{}
				g.Expect(k8sClient.Get(ctx, dbKey, got)).To(Succeed())
				cond := meta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionTypeReady)
				g.Expect(cond).NotTo(BeNil())
				g.Expect(cond.Status).To(Equal(metav1.ConditionFalse))
				g.Expect(cond.Reason).To(Equal("Stopped"))
			}, defaultTimeout, defaultPolling).Should(Succeed())
			Consistently(func() error {
				return k8sClient.Get(ctx, pvcKey, &corev1.PersistentVolumeClaim{})
			}, 2*time.Second, defaultPolling).Should(Succeed())

			setReplicas(1)
			expectStatefulSetReplicas(1)
			Eventually(func(g Gomega) {
				got := &supabasev1alpha1.SingleDatabase{}
				g.Expect(k8sClient.Get(ctx, dbKey, got)).To(Succeed())
				cond := meta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionTypeReady)
				g.Expect(cond).NotTo(BeNil())
				g.Expect(cond.Reason).To(Equal("StatefulSetNotReady"))
			}, defaultTimeout, defaultPolling).Should(Succeed())
		})
	})
})
