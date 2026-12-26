# Custom Resources

The Operator defines 14 namespaced resources in `core.supabase.io/v1alpha1`. A `Project` references one database through `spec.databaseRef`. Each component references that project through `spec.projectRef.name`. All references stay in the same namespace.

For a Helm-managed project, change the [chart values](helm.md) and let Helm update the resources. The examples below show the API objects behind those values.

## Database resources

Both kinds publish the connection parameters and a password reference in `status.resolvedDatabase`.

| Kind and sample | Fields under `spec` | Meaning of `Ready=True` |
| --- | --- | --- |
| [SingleDatabase](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/singledatabase.yaml) | `replicas` accepts `1` (default) or `0` to stop Postgres while keeping the PVC. `pod`, `service`, and `storage` customize the Pod, Service, and PVC. | The Postgres StatefulSet has a ready replica. |
| [ExternalDatabase](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/externaldatabase.yaml) | Requires `host`, `port`, `dbName`, `user`, `passwordRef.name`, and `passwordRef.key`. | The referenced Secret and key exist. The controller does not test database connectivity or compatibility. |

!!! warning "Use a dedicated, compatible external database"

    The Project synchronization Jobs can reset role passwords and recreate the `_supavisor` schema even with bootstrap disabled. Review [Use an External Database](../guides/external-database.md) before connecting a project.

## Project

| Field under `spec` | Purpose |
| --- | --- |
| `publicUrl` | Required public base URL for the gateway. |
| `databaseRef.kind`, `databaseRef.name` | Required kind and name of the `SingleDatabase` or `ExternalDatabase`. |
| `bootstrap.enable`, `bootstrap.pod` | Enable initial database setup (default `true`) and customize its Job's Pod template. |
| `jwtExpSec` | JWT lifetime in seconds. Defaults to `3600` and must be positive. |
| `postgrest.schemas`, `postgrest.maxRows`, `postgrest.extraSearchPath` | Defaults shared by Rest and Studio. An empty `extraSearchPath` disables the additional search path. |

The sample below references the `SingleDatabase` named `supabase` and shows the default PostgREST settings.

```yaml title="project.yaml"
--8<-- "project.yaml"
```

## Components

Each component requires an immutable `spec.projectRef.name`. Only one resource of each kind can reference a given project. Duplicate resources report `ConflictingComponents`.

- `spec.config` supplies Kubernetes environment variables. The Operator merges entries by name and then applies the `spec.pod` template overlay.
- `spec.service` customizes the Service metadata and spec for all components except Vector. The Operator controls the name and namespace.
- `spec.replicas` defaults to `1` and accepts nonnegative values. Supavisor and Vector omit this field.
- `spec.storage` customizes the PVC spec for Storage and Studio.

| Kind and sample | Workload | Responsibility and dependencies |
| --- | --- | --- |
| [Envoy](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/envoy.yaml) | Deployment | Routes HTTP requests to the project's available components. |
| [Auth](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/auth.yaml) | Deployment | Runs the authentication service with the project's JWT settings. |
| [Rest](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/rest.yaml) | Deployment | Serves the Data API through PostgREST. |
| [Realtime](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/realtime.yaml) | Deployment | Serves Realtime connections and events. |
| [Meta](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/meta.yaml) | Deployment | Provides the Postgres management API for Studio. |
| [Studio](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/studio.yaml) | StatefulSet | Runs the dashboard. Requires Meta and Envoy. |
| [Storage](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/storage.yaml) | StatefulSet | Runs the Storage API and imgproxy. A PVC is created even with an S3 backend. |
| [EdgeRuntime](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/edgeruntime.yaml) | Deployment | Runs Edge Functions. Requires Envoy. |
| [Supavisor](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/supavisor.yaml) | Deployment | Pools database connections with one replica. |
| [Analytics](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/analytics.yaml) | Deployment | Stores and queries logs. Only one Analytics resource can use a given database reference in a namespace. |
| [Vector](https://github.com/supabase-community/supabase-kubernetes/blob/main/config/samples/vector.yaml) | DaemonSet | Collects Pod logs on Linux nodes. Requires Analytics, access to `/var/log/pods`, and cluster-wide metadata permissions. |

This Rest resource connects to the sample project through `projectRef.name`.

```yaml title="rest.yaml"
--8<-- "rest.yaml"
```

## Inspect the installed API

```bash
kubectl api-resources --api-group=core.supabase.io
kubectl explain projects.spec --api-version=core.supabase.io/v1alpha1
kubectl -n supabase-project describe projects.core.supabase.io supabase-project
```

Check `status.conditions` for `Ready=True` with an `observedGeneration` equal to `metadata.generation`. Check each enabled component separately. Use `reason` and `message` to [troubleshoot](../guides/troubleshooting.md) pending dependencies, failed Jobs, or workloads still rolling out.
