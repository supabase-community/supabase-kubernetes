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
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Command execution", func() {
	It("keeps stderr out of successful stdout", func() {
		dir := GinkgoT().TempDir()
		out, err := runCommand(context.Background(), dir, "sh", "-c", "printf stdout; printf stderr >&2")
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(Equal("stdout"))
	})
	It("includes stderr when a process fails", func() {
		_, err := runCommand(context.Background(), GinkgoT().TempDir(), "sh", "-c", "printf diagnostic >&2; exit 3")
		Expect(err).To(MatchError(ContainSubstring("diagnostic")))
	})
	It("reports missing executables", func() {
		_, err := runCommand(context.Background(), GinkgoT().TempDir(), "missing-e2e-executable")
		Expect(err).To(HaveOccurred())
	})
	It("honors cancellation", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := runCommand(ctx, GinkgoT().TempDir(), "sh", "-c", "exit 0")
		Expect(err).To(MatchError(ContainSubstring("context canceled")))
	})
	It("runs in the requested directory", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "marker"), []byte("working directory"), 0600)).To(Succeed())
		out, err := runCommand(context.Background(), dir, "sh", "-c", "cat marker")
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(Equal("working directory"))
	})
})
