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

package project

import (
	"context"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	core "github.com/supabase-community/supabase-kubernetes/api/v1alpha1"
	"github.com/supabase-community/supabase-kubernetes/internal/defaults/project"
	"github.com/supabase-community/supabase-kubernetes/internal/reconciler"
)

func (r *Reconciler) reconcileBootstrap(ctx context.Context, p *core.Project, db *core.ResolvedDatabase, uid types.UID) (bool, error) {
	enabled := p.Spec.Bootstrap == nil || ptr.Deref(p.Spec.Bootstrap.Enable, true)
	target := project.BootstrapTarget(uid, db)
	job := &batchv1.Job{}
	key := client.ObjectKey{Name: project.BootstrapJobName(p), Namespace: p.Namespace}
	err := r.Get(ctx, key, job)
	switch {
	case apierrors.IsNotFound(err):
		if !enabled || p.Status.BootstrapTarget == target {
			return true, nil
		}
		err = r.createBootstrap(ctx, p, db, target)
	case err != nil:
		return false, err
	case !metav1.IsControlledBy(job, p):
		if !enabled {
			return true, nil
		}
		err = fmt.Errorf("bootstrap Job %s is not controlled by this Project", job.Name)
	case !enabled || job.Annotations[project.BootstrapTargetAnnotation] != target:
		if job.DeletionTimestamp.IsZero() {
			err = r.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationForeground), client.Preconditions{UID: &job.UID})
		}
	case p.Status.BootstrapTarget == target:
		// Retain failed Jobs for inspection. Only successful Jobs get a TTL.
		if job.DeletionTimestamp.IsZero() && job.Spec.TTLSecondsAfterFinished == nil {
			patch := client.MergeFrom(job.DeepCopy())
			job.Spec.TTLSecondsAfterFinished = ptr.To(project.DefaultTTLSecondsAfterFinished)
			if err := r.Patch(ctx, job, patch); err != nil {
				return false, client.IgnoreNotFound(err)
			}
		}
		return true, nil
	case !job.DeletionTimestamp.IsZero():
		// The owned Job watch resumes reconciliation once deletion completes.
	case job.Status.Succeeded > 0:
		p.Status.BootstrapTarget = target
		return false, reconciler.UpdateStatus(ctx, r.Client, p)
	default:
		for _, condition := range job.Status.Conditions {
			if condition.Type == batchv1.JobFailed && condition.Status == corev1.ConditionTrue {
				reconciler.SetNotReady(p, "BootstrapFailed", fmt.Sprintf("Bootstrap Job %s failed: %s", job.Name, condition.Message))
				return false, reconciler.UpdateStatus(ctx, r.Client, p)
			}
		}
		err = r.ensureBootstrapConfigMap(ctx, p)
	}
	if err != nil {
		reconciler.SetNotReady(p, "BootstrapFailed", err.Error())
		if statusErr := reconciler.UpdateStatus(ctx, r.Client, p); statusErr != nil {
			return false, statusErr
		}
		return false, err
	}
	reconciler.SetNotReady(p, "BootstrapInProgress", "Waiting for database bootstrap")
	return false, reconciler.UpdateStatus(ctx, r.Client, p)
}

func (r *Reconciler) ensureBootstrapConfigMap(ctx context.Context, p *core.Project) error {
	cm, err := project.BootstrapConfigMap(p)
	if err != nil {
		return err
	}
	_, err = reconciler.EnsureResource(ctx, r.Client, cm, p, reconciler.MutateConfigMap())
	return err
}

func (r *Reconciler) createBootstrap(ctx context.Context, p *core.Project, db *core.ResolvedDatabase, target string) error {
	if err := r.ensureBootstrapConfigMap(ctx, p); err != nil {
		return err
	}
	job, err := project.BootstrapJob(p, db, target)
	if err != nil {
		return err
	}
	if err := controllerutil.SetControllerReference(p, job, r.Scheme); err != nil {
		return err
	}
	return r.Create(ctx, job)
}
