# Update Your Deployment

Upgrade the Operator and its CRDs first. Check existing projects, then upgrade each project release to the same version.

!!! warning "Plan a maintenance window across namespaces"
    The new Operator can change workloads in every project as soon as it starts, even before you upgrade the project charts.

## Prepare for the update

1. [Check the installed versions](../reference/helm.md#versions) and read the [release notes](https://github.com/supabase-community/supabase-kubernetes/releases). Review database requirements and changes to chart values.
2. Back up Postgres, including its encryption keys, Storage objects, and [project Secrets](../reference/secrets.md). Verify that you can restore them. A Helm rollback cannot undo SQL changes or restore deleted data.
3. Review your saved overrides for both releases. Use `helm get values supabase-project -n supabase-project` to check the current project overrides in a private terminal. Check the Operator release the same way.

Select the documentation for the target release and set the version in your shell.

--8<-- "chart-version.txt"

Compare your overrides with the target defaults. Pay special attention to [lists that Helm replaces](../configuration.md#customize-components).

```bash
helm show values oci://ghcr.io/supabase-community/charts/supabase-operator \
  --version "$SUPABASE_VERSION"
helm show values oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION"
```

## Check compatibility with the updated service images

This image set follows [Supabase self-hosted 0.8.7](https://github.com/supabase/supabase/pull/55642). Review these changes before upgrading the Operator, because it can roll out the new images before you upgrade the project chart:

- **Edge Functions:** Edge Runtime v1.82.0 removes the built-in ONNX backend used by `@huggingface/transformers` and the `caches` global. Update affected functions and test them before upgrading. `Supabase.ai.Session` is not affected. If you override the managed Functions router, reconcile it with the new runtime's worker error codes.
- **Storage:** The new Storage image re-enables row-level security on its own tables if you disabled it. Before upgrading, review policies for affected tables and verify that expected operations still work for `anon` and `authenticated` in a test project.

## Upgrade the Operator

The commands below assume you saved all overrides in `operator-values.yaml` and `project-values.yaml`. Omit the corresponding `-f` option for a release installed with defaults.

```bash
helm upgrade supabase-operator \
  oci://ghcr.io/supabase-community/charts/supabase-operator \
  --namespace supabase-operator --version "$SUPABASE_VERSION" \
  -f operator-values.yaml --wait --timeout 5m
kubectl get projects.core.supabase.io -A
```

[Check the manager and CRDs](../quick-start.md#install-the-operator) and verify the components in each project namespace. Resolve [reconciliation failures](troubleshooting.md) before continuing.

## Upgrade each project

Start with one project. Adjust the release name, namespace, and values file for each subsequent project.

```bash
helm upgrade supabase-project \
  oci://ghcr.io/supabase-community/charts/supabase-project \
  --namespace supabase-project --version "$SUPABASE_VERSION" \
  -f project-values.yaml
```

[Verify the deployment](../quick-start.md#verify-the-deployment). For each updated resource, the `Ready` condition should be true and its `observedGeneration` should match `metadata.generation`. Wait for the workloads to finish rolling out.

```bash
kubectl -n supabase-project rollout status deployment,statefulset,daemonset --timeout=5m
```

Check [API access](api-keys.md#verify-the-key), sign-in, file downloads, and any deployed Edge Functions before moving to the next project.
