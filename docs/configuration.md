# Configuration

Keep cluster-wide settings in `operator-values.yaml` and each project's overrides in its own `project-values.yaml`. Pass the appropriate file with `-f` when you [install](quick-start.md) or [apply changes](#apply-changes).

The project chart renders [custom resources](reference/custom-resources.md). The Operator reconciles those resources into workloads. Direct edits to generated Deployments or StatefulSets can disappear during reconciliation.

## Configure the Operator

If your cluster uses the default DNS domain `cluster.local`, skip this example. Otherwise, replace `lab.local` with the cluster's DNS domain and save the settings in `operator-values.yaml`. Add `-f operator-values.yaml` to the Operator install command.

```yaml title="cluster-domain.yaml"
--8<-- "cluster-domain.yaml"
```

The Operator uses this domain to build internal Service addresses across all projects. Keep `--leader-elect` when replacing `manager.args`.

## Configure a project

Start with the settings you want to change. If you already have overrides, merge new settings into the same file. Each top-level key should appear only once.

| To configure | Set in `project-values.yaml` |
| --- | --- |
| Public gateway URL | `project.publicUrl`, for example `https://supabase.example.com`. Match the [Ingress hostname](guides/ingress-and-https.md). |
| App redirects and sign-up | `auth.config`. Set `GOTRUE_SITE_URL` to your application's URL. See [Configure Auth](guides/configure-auth.md). |
| JWT lifetime | `project.jwtExpSec` in seconds. This does not rotate [API keys](guides/api-keys.md). |
| Data API | Set `schemas`, `maxRows`, and `extraSearchPath` under `project.postgrest`. Rest and Studio share these defaults. |

Exposing a schema does not grant table access. Review [Data API permissions](https://supabase.com/docs/guides/api/securing-your-api) before exposing application data.

### Database and persistent storage

Choose a database before installation. The default `SingleDatabase` runs one Postgres instance. To supply your own, follow [Use an External Database](guides/external-database.md).

Keep `project.bootstrap.enable` enabled for a new database. The Operator records completed setup and skips it on subsequent reconciliations. Use `project.bootstrap.pod` to customize the setup Job.

Set `storageClassName`, `accessModes`, and `resources.requests.storage` under `singleDatabase.storage`, `storage.storage`, or `studio.storage`. The Operator rejects changes to the storage class or access modes on an existing PVC.

To expand a PVC, check its StorageClass and current capacity.

```bash
kubectl -n supabase-project get pvc
kubectl get storageclass
```

Confirm that `ALLOWVOLUMEEXPANSION` is `true` for the claim's StorageClass and that the storage driver supports expansion. You cannot shrink a volume.

Increase the storage request in `project-values.yaml`. For example, to expand the default Postgres volume from 20 Gi to 40 Gi, set `singleDatabase.storage.resources.requests.storage` to `40Gi`. [Apply the changes](#apply-changes), then run `kubectl -n supabase-project get pvc` again to verify the new capacity.

### Customize components

Use the component's `enable` flag to include it in the release. Check [component dependencies](reference/custom-resources.md#components) before disabling a service.

- Set `replicas` where supported.
- Use `config` for environment variables. Reference [Secrets](reference/secrets.md) with `valueFrom.secretKeyRef`.
- Use `service` to customize Service metadata or networking. Preserve the [ports used internally](reference/services.md).

Set CPU and memory requests and limits on the named container under `pod.spec.containers`. For Auth, merge this example into `project-values.yaml` and adjust the values for your workload.

```yaml title="auth-resources.yaml"
--8<-- "auth-resources.yaml"
```

!!! warning "Helm replaces lists"
    Keep all required entries when overriding `config`, `containers`, `volumes`, or `extraObjects`. For example, replacing `extraObjects` removes the default `hello` ConfigMap unless you include it. Update the function mounts in both Edge Runtime and Studio if you remove it.

After Helm combines values, the Operator merges `config` entries with its own environment variables by name, then applies the Pod template overrides. See [Run Edge Functions](guides/edge-functions.md) for an example with volumes and a sidecar.

When data changes in a Secret or ConfigMap referenced by a component's environment variables or volumes, the Operator automatically rolls out new Pods for that component.

### Enable logs and analytics

Set `analytics.enable` to `true` for log analytics in Studio. To collect Kubernetes logs, also set `vector.enable` to `true`. Vector runs as root on Linux nodes, mounts `/var/log/pods` read-only, and uses cluster-wide RBAC. Check your cluster's admission policies first.

## Apply changes

Keep `SUPABASE_VERSION` set to the [installed chart version](reference/helm.md#versions) without the `v` prefix. In a new shell, you can read it from the project release with `jq`.

```bash
SUPABASE_VERSION=$(helm list -n supabase-project --filter '^supabase-project$' -o json |
  jq -er '.[0].chart | sub("^supabase-project-"; "")')
```

Confirm both charts have the same version. To change versions, follow [Update Your Deployment](guides/updating.md). Otherwise, run the command for the release you changed with all your overrides, including any values originally passed with `--set`.

=== "Project"

    ```bash
    helm upgrade supabase-project \
      oci://ghcr.io/supabase-community/charts/supabase-project \
      --namespace supabase-project --version "$SUPABASE_VERSION" \
      -f project-values.yaml
    ```

=== "Operator"

    ```bash
    helm upgrade supabase-operator \
      oci://ghcr.io/supabase-community/charts/supabase-operator \
      --namespace supabase-operator --version "$SUPABASE_VERSION" \
      -f operator-values.yaml --wait --timeout 5m
    ```

[Verify the deployment](quick-start.md#verify-the-deployment) after reconciliation. For a changed resource, check that the `Ready` condition reflects the current generation. See [Troubleshooting](guides/troubleshooting.md) if the update stalls.

## Get the example files

To edit the examples locally, download the matching chart into a clean working directory. The files are under `charts/supabase-project/examples/`. For Operator examples, use `supabase-operator` in the OCI URL.

```bash
helm pull oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION" --untar --untardir charts
```
