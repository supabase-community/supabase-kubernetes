# Troubleshooting

If a Helm install succeeds but a service is unavailable, check the database, the Project, and the affected component in that order. Each has its own `Ready` condition.

```bash
kubectl -n supabase-project get singledatabases,externaldatabases,projects,envoys,studios
kubectl -n supabase-project describe project supabase-project
kubectl -n supabase-project get pods,pvc,jobs
kubectl -n supabase-project get events --sort-by=.metadata.creationTimestamp
```

After an update, compare the resource generation with the generation the Operator has processed. For example, check Auth with the following command.

```bash
kubectl -n supabase-project get auths.core.supabase.io supabase-project \
  -o custom-columns='GENERATION:.metadata.generation,OBSERVED:.status.conditions[?(@.type=="Ready")].observedGeneration,READY:.status.conditions[?(@.type=="Ready")].status'
```

Wait for `OBSERVED` to match `GENERATION` and `READY` to become `True`. A previous generation's status can remain visible during reconciliation.

## Helm cannot find a resource type

Check that the [Operator installation](../quick-start.md) created the CRDs and that the manager is available before installing the project.

```bash
kubectl get crd projects.core.supabase.io
kubectl -n supabase-operator rollout status deployment/supabase-operator-controller-manager
```

## The database stays unready

If the Project reports `DatabaseNotReady` or `DatabaseResolutionFailed`, check that `spec.databaseRef` points to the right resource in the project namespace.

=== "Managed Postgres"

    Inspect the StatefulSet readiness and PVC events. For a pending claim, check that the selected StorageClass supports the requested access mode and capacity.

    ```bash
    kubectl -n supabase-project describe singledatabase supabase-project
    kubectl -n supabase-project describe pvc supabase-project-postgres-data
    ```

=== "External Postgres"

    For `SecretNotFound` or `SecretKeyNotFound`, compare the [password reference](external-database.md) with the Secret name and key in the same namespace.

    ```bash
    kubectl -n supabase-project describe externaldatabase supabase-project
    kubectl -n supabase-project describe secret external-postgres
    ```

## A Project Job fails

Match the Project's `Ready` reason to the Job. Inspect its logs before retrying.

| Reason | Job | What to check |
| --- | --- | --- |
| `BootstrapFailed` | `supabase-project-bootstrap` | Database connectivity, extensions, and permissions to run the setup SQL |
| `SyncJWTJobFailed` | `supabase-project-sync-jwt` | Access to `postgres` and permission to change database settings |
| `SyncPasswordJobFailed` | `supabase-project-sync-password` | Access to `_supabase`, required roles, and schema ownership |

For example, inspect a failed bootstrap with these commands.

```bash
kubectl -n supabase-project describe job supabase-project-bootstrap
kubectl -n supabase-project logs job/supabase-project-bootstrap --tail=80
```

## The Project is ready but a component is unavailable

Inspect the affected [custom resource](../reference/custom-resources.md). For example, check Envoy if Studio and the APIs are both unreachable.

```bash
kubectl -n supabase-project describe envoy supabase-project
kubectl -n supabase-operator logs deployment/supabase-operator-controller-manager -c manager --tail=100
```

For `ConflictingComponents` or `AmbiguousDependency`, check for multiple resources of the same kind referencing the same Project. For `DependencyNotFound`, check the named dependency in your Helm values.

If [local access through Envoy](../quick-start.md#access-supabase-studio) works, check the Ingress host, TLS certificate, and `project.publicUrl`. For an API request that returns `401`, [verify the API key](api-keys.md#verify-the-key).
