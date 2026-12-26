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

package auth

import (
	"testing"

	supabasev1alpha1 "github.com/supabase-community/supabase-kubernetes/api/v1alpha1"
	"github.com/supabase-community/supabase-kubernetes/internal/defaults"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func TestAuthDeploymentDatabaseIdleTimeout(t *testing.T) {
	const envName = "GOTRUE_DB_CONN_MAX_IDLE_TIME"
	for _, tc := range []struct {
		name   string
		config []corev1.EnvVar
		want   string
	}{
		{name: "default", want: "1s"},
		{name: "explicit override", config: []corev1.EnvVar{{Name: envName, Value: "30s"}}, want: "30s"},
		{name: "explicitly disabled", config: []corev1.EnvVar{{Name: envName, Value: "0s"}}, want: "0s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := defaults.NewContext(&supabasev1alpha1.Project{})
			project.Spec.JWTExpSec = ptr.To(int32(3600))
			project.Spec.Auth = &supabasev1alpha1.AuthSpec{Config: tc.config}
			deployment, err := AuthDeployment(project, &supabasev1alpha1.ResolvedDatabase{})
			if err != nil {
				t.Fatal(err)
			}

			count := 0
			for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
				if env.Name != envName {
					continue
				}
				count++
				if env.Value != tc.want || env.ValueFrom != nil {
					t.Errorf("%s = %+v, want literal value %q", envName, env, tc.want)
				}
			}
			if count != 1 {
				t.Errorf("found %d entries for %s, want exactly one", count, envName)
			}
		})
	}
}
