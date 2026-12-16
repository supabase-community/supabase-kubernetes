# Troubleshooting

Start with the first failing resource. The `Ready` reason and message usually identify the next object to inspect.

```bash
kubectl -n supabase get singledatabases,externaldatabases,projects,envoys,studios
kubectl -n supabase describe project supabase
kubectl -n supabase get pods,pvc,jobs
kubectl -n supabase get events --sort-by=.metadata.creationTimestamp
```

## Installation

??? question "Helm cannot find a chart or resource type"
    Check both OCI references and the [release version](../reference/versions.md). Run `helm show chart` with the same reference and version. For missing resource types, verify `kubectl get crd projects.core.supabase.io` and wait for the Operator rollout before installing the project.

??? question "Pods stay Pending or ContainerCreating"
    Run `kubectl -n supabase describe pod <pod-name>`. For unbound claims check [StorageClass settings](../configure/volumes.md). For scheduling failures check available memory, node selectors and taints. On a fresh cluster, large image downloads can take several minutes. Look for `Pulled` events or registry errors before retrying.

??? question "Project reports DatabaseNotReady or DatabaseResolutionFailed"
    Check the database condition first. For managed Postgres inspect its Pod and PVC. For [external Postgres](../configure/external-database.md) check that the referenced Secret and password key exist in the project namespace.

??? question "Bootstrap or credential synchronization fails"
    Look for `BootstrapFailed`, `SyncJWTJobFailed` or `SyncPasswordJobFailed`. Inspect the corresponding Job before changing settings.

    ```bash
    kubectl -n supabase get jobs
    kubectl -n supabase logs job/supabase-bootstrap --tail=80
    ```

    Substitute the failing Job name. Check database connectivity, required roles and extensions. Preserve the failure details before retrying.

## Access and services

??? question "Studio requests a password or returns a gateway error"
    A Basic authentication prompt is expected. Use the [Studio credentials](../configure/access.md). For a gateway error, compare the local tunnel with the public URL. Check the Envoy and Studio conditions, Ingress hostname and named port.

??? question "An API request returns 401, 403 or no rows"
    Check the API key type and user session. Verify the exposed schema, role grants and [RLS policies](../configure/data-api.md). Test as the intended user. Avoid distributing a server key to fix a client error.

??? question "Sign-in returns to localhost"
    Verify [site and redirect URLs](../configure/urls.md). Inspect the effective `auth.config` list after merging Helm values and request a new email link.

??? question "A function is missing or fails to load"
    Check `kubectl -n supabase logs deployment/supabase-edge-runtime -c edge-runtime`. Verify the filename, `subPath` mount and dependency downloads. If using Git, check the sync sidecar in both Studio and Edge Runtime.

Still blocked? Collect [controller logs](monitoring.md) and [open an issue](../community/help.md) with a redacted reproduction.
