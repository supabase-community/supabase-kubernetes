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
	"encoding/json"
	"fmt"
	"regexp"
)

const repository = "supabase-community/supabase-kubernetes"

var stableTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// Release contains the GitHub metadata used to select the upgrade baseline.
type Release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// IsStable reports whether the release is a published vX.Y.Z operator version.
func (r Release) IsStable() bool {
	return !r.Draft && !r.Prerelease && stableTag.MatchString(r.Tag)
}

// GetLatestRelease retrieves the latest GitHub release metadata.
func GetLatestRelease(ctx context.Context, config Config) (Release, error) {
	out, err := run(ctx, config, "curl", "--fail", "--silent", "--show-error", "--max-time", "30",
		"https://api.github.com/repos/"+repository+"/releases/latest")
	if err != nil {
		return Release{}, err
	}
	var release Release
	if err := json.Unmarshal([]byte(out), &release); err != nil {
		return Release{}, fmt.Errorf("decode latest GitHub release: %w", err)
	}
	return release, nil
}

// CloneRelease checks out the specified tag in dir.
func CloneRelease(ctx context.Context, config Config, tag, dir string) error {
	_, err := run(ctx, config, "git", "clone", "--depth=1", "--branch", tag,
		"https://github.com/"+repository+".git", dir)
	return err
}
