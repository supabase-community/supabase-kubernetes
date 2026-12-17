# Releasing the Operator and charts

Releases start with a pull request prepared by Release Please. You review the
version and changelog, then merge that PR to publish the Operator image and the
`supabase-operator` and `supabase-project` charts together.

## 1. Prepare your changes

Use Conventional Commits so Release Please can propose a version and describe
your changes in the release notes:

| Commit example | Proposed bump |
| --- | --- |
| `fix(storage): correct bucket permissions` | Patch: `0.8.6` → `0.8.7` |
| `feat(charts): add a configuration option` | Minor: `0.8.6` → `0.9.0` |
| `feat(api)!: remove a deprecated field` | Major: `0.8.6` → `1.0.0` |

You can also mark a breaking change with a `BREAKING CHANGE:` footer in the
commit body. Describe what users need to change when upgrading.

When squash-merging a PR, make sure the final commit message preserves the type,
scope and any breaking-change information. Merge your changes into `main` through
the usual review process. Release Please will create or update the release PR;
merging an ordinary contribution does not publish a release immediately.

## 2. Review the release PR

Open the release PR created by Release Please and check:

- The proposed version is the one you intend to publish. The Operator and both
  charts share this version.
- The matching Supabase self-hosted tag exists and the changes are compatible
  with that upstream release.
  Check the [upstream changelog](https://github.com/supabase/supabase/blob/master/docker/CHANGELOG.md)
  and compare the [shared documentation version](docs/includes/chart-version.txt)
  with both charts. See [Helm versions](docs/reference/helm.md#versions).
- The changelog accurately describes the changes and any upgrade instructions.
- The **CI** checks pass. If GitHub asks for approval to run workflows on the
  bot's PR, approve the runs and wait for the results.

Keep the release PR open until you are ready to publish. If the version is wrong,
change it using the next section before merging.

## 3. Choose a different version

Add `Release-As: X.Y.Z` to the **body** of a commit that reaches `main`. For
example, to request `0.8.7`:

```bash
git commit --allow-empty -m "chore: release 0.8.7" -m "Release-As: 0.8.7"
git push origin main
```

Run this from an up-to-date local `main` if direct pushes are permitted. Otherwise,
include the trailer in a PR and preserve it in the final squash commit body.
Replace `0.8.7` with your intended version, greater than the last published one.

Wait for Release Please to update the release PR. Review the new version and
changelog and wait for CI again. Changing only the PR title does not select the
release version; you do not need to edit chart versions manually.

## 4. Publish and confirm

Merge the approved release PR. In GitHub, open **Actions → Release** and follow
the run for that merge. The **Prepare release** job creates the GitHub Release,
and **Publish artifacts** publishes the image and charts. **Release documentation**
then builds the site from the same tag, including its chart examples.

Wait for the full run to succeed: a GitHub Release may appear before all uploads
finish. Check the run summary for the published artifacts, and find the release
notes on the repository's **Releases** page.

| Artifact | Published reference |
| --- | --- |
| Operator image | `ghcr.io/supabase-community/supabase-operator:vX.Y.Z` |
| Operator chart | `oci://ghcr.io/supabase-community/charts/supabase-operator` |
| Project chart | `oci://ghcr.io/supabase-community/charts/supabase-project` |
| Documentation | `https://supabase-community.github.io/supabase-kubernetes/vX.Y.Z/` |

Use `--version X.Y.Z` for either chart. After GitHub Pages finishes building,
select `vX.Y.Z` in [Deploy with Helm](https://supabase-community.github.io/supabase-kubernetes/quick-start/)
and confirm that `SUPABASE_VERSION` matches. The `latest` entry follows `main`.
The history starts with the first release that includes the Zensical site.

## 5. Resume a failed publication

Open the failed run under **Actions → Release**, inspect the failed step and
address the reported problem. Choose **Re-run jobs → Re-run failed jobs** to retry.

To resume publication separately:

1. Open **Actions → Release → Run workflow**.
2. Select the `main` branch.
3. Enter the existing release tag, including the `v` prefix, such as `v0.8.7`.
4. Run the workflow and wait for **Publish artifacts** and **Release documentation** to succeed.

Retrying an existing tag keeps its documentation snapshot and requests another
Pages build. It leaves `latest` and the other releases unchanged.

Use the tag of the failed release, not a new version. Compatible artifacts that
were already published are reused. If the workflow reports conflicting content,
investigate it before retrying; do not overwrite or delete the existing release.
Manual recovery applies to releases created with this workflow.
