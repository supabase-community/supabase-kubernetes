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
	"crypto/sha256"
	"fmt"
	"strconv"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"

	core "github.com/supabase-community/supabase-kubernetes/api/v1alpha1"
	"github.com/supabase-community/supabase-kubernetes/internal/assets"
	"github.com/supabase-community/supabase-kubernetes/internal/defaults"
	"github.com/supabase-community/supabase-kubernetes/internal/helper"
)

const (
	BootstrapTargetAnnotation = "core.supabase.io/bootstrap-target"
	bootstrapPath             = "/etc/supabase/bootstrap"
)

func BootstrapJobName(p *core.Project) string {
	return helper.ResourceName(p.Name, "bootstrap")
}

// BootstrapTarget identifies a database independently of credentials and bootstrap content.
func BootstrapTarget(uid types.UID, db *core.ResolvedDatabase) string {
	return fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%d\x00%s", uid, db.Host, db.Port, db.DBName)))
}

func BootstrapConfigMap(p *core.Project) (*corev1.ConfigMap, error) {
	data := map[string]string{"bootstrap.sql": assets.BootstrapScript}
	entries, err := assets.DatabaseSQL.ReadDir("db")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		sql, err := assets.DatabaseSQL.ReadFile("db/" + entry.Name())
		if err != nil {
			return nil, err
		}
		data[entry.Name()] = string(sql)
	}
	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: BootstrapJobName(p), Namespace: p.Namespace, Labels: ProjectLabels(p)},
		Data:       data,
	}, nil
}

func BootstrapJob(p *core.Project, db *core.ResolvedDatabase, target string) (*batchv1.Job, error) {
	var overlay *corev1.PodTemplateSpec
	if p.Spec.Bootstrap != nil {
		overlay = p.Spec.Bootstrap.Pod
	}
	template, err := helper.Overlay(corev1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{Labels: ProjectLabels(p)},
		Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyOnFailure,
			Containers: []corev1.Container{{
				Name:            "bootstrap",
				Image:           defaults.DefaultPostgresImage,
				ImagePullPolicy: corev1.PullIfNotPresent,
				WorkingDir:      bootstrapPath,
				Command:         []string{"psql"},
				Args:            []string{"-X", "-v", "ON_ERROR_STOP=1", "-f", "bootstrap.sql"},
				Env: []corev1.EnvVar{
					helper.EnvVar("PGHOST", db.Host),
					helper.EnvVar("PGPORT", strconv.Itoa(int(db.Port))),
					helper.EnvVar("PGUSER", db.User),
					helper.EnvVarFromSecret("PGPASSWORD", db.PasswordRef.Name, db.PasswordRef.Key),
					helper.EnvVar("PGDATABASE", db.DBName),
				},
				VolumeMounts: []corev1.VolumeMount{{Name: "bootstrap", MountPath: bootstrapPath, ReadOnly: true}},
			}},
			Volumes: []corev1.Volume{{
				Name: "bootstrap",
				VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: BootstrapJobName(p)},
				}},
			}},
		},
	}, overlay)
	if err != nil {
		return nil, err
	}
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: BootstrapJobName(p), Namespace: p.Namespace, Labels: ProjectLabels(p),
			Annotations: map[string]string{BootstrapTargetAnnotation: target}},
		Spec: batchv1.JobSpec{BackoffLimit: ptr.To(DefaultBackoffLimit), Template: template},
	}, nil
}
