# Helm configuration

Keep a single `values.yaml` for each project and a separate `operator-values.yaml` for cluster-wide settings. The examples in **Configure** modify the project unless stated otherwise.

## Start from the installed release

Check the installed version in the `CHART` column. Use the same version for configuration changes. Follow [Upgrading](../operate/upgrading.md) to switch versions.

```bash
helm list -n supabase
helm list -n supabase-operator
```

Use the `SUPABASE_VERSION` variable from the [Quick start](../quick-start.md). In a new shell, set it to the installed chart version without the leading `v`.

```bash
helm show values oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION"
```

If you followed the Quick start, save the following settings in your project directory. If you already have custom settings, inspect `helm get values supabase -n supabase` privately and keep all existing overrides.

```yaml title="values.yaml"
fullnameOverride: supabase # (1)!
project:
  publicUrl: http://localhost:8000 # (2)!
```

1.  Preserve this name across upgrades. A different name can replace resources and their storage.
2.  This address is for the local tunnel. Change it when you [publish the gateway](ingress.md).

## Merge your settings

Edit the matching section in your existing file. Use each top-level key once. Keep passwords and tokens in Kubernetes Secrets and refer to them by name and key.

!!! warning "Helm replaces lists"
    Helm merges maps but replaces whole lists such as `auth.config`, `containers`, `volumes` and `extraObjects`. Start from the chart defaults when editing a list, then keep every entry you still need. This matters especially for [Edge Functions](functions.md).

## Apply changes

Preview the resources locally. Rendered output can contain sensitive values. Review the names, storage and enabled components before applying.

```bash
helm template supabase oci://ghcr.io/supabase-community/charts/supabase-project \
  --namespace supabase --version "$SUPABASE_VERSION" -f values.yaml
```

```bash
helm upgrade supabase oci://ghcr.io/supabase-community/charts/supabase-project \
  --namespace supabase --version "$SUPABASE_VERSION" -f values.yaml
kubectl -n supabase get projects,pods,jobs
```

Watch the affected [component](../reference/resources.md) and confirm the change through its API. Project readiness covers shared setup. Each service reports its own status.

??? example "Apply Operator settings instead"
    Keep existing manager, image and CRD settings in `operator-values.yaml`. This update affects the entire cluster.

    ```bash
    helm upgrade supabase-operator oci://ghcr.io/supabase-community/charts/supabase-operator \
      --namespace supabase-operator --version "$SUPABASE_VERSION" \
      -f operator-values.yaml --wait --timeout 5m
    ```

    See the [Operator chart reference](../reference/operator.md).
