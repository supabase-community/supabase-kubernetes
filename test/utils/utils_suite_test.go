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
	"errors"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestUtils(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Utils Suite")
}

type commandRecorder struct {
	calls  []string
	failAt int
	output string
}

var errCommandFailed = errors.New("command failed")

func (r *commandRecorder) run(_ context.Context, dir, name string, args ...string) (string, error) {
	r.calls = append(r.calls, dir+": "+name+" "+strings.Join(args, " "))
	if len(r.calls) == r.failAt {
		return "diagnostic", errCommandFailed
	}
	return r.output, nil
}

// Tests replacing the package executor must remain sequential.
func stubCommands(replacement func(context.Context, string, string, ...string) (string, error)) {
	original := executeCommand
	executeCommand = replacement
	DeferCleanup(func() { executeCommand = original })
}

func testConfig() Config {
	return Config{
		Kind: "kind", Helm: "helm", Kubectl: "kubectl", ContainerTool: "docker",
		Cluster: "supabase-test-e2e", Image: "supabase-operator", ImageTag: "e2e",
		RepoRoot: "/repo", Kubeconfig: "/tmp/e2e-config",
	}
}
