# Custom resources

The Operator watches namespaced resources in `core.supabase.io/v1alpha1`. Use their status to trace a deployment from the database to the service that handles a request. Make configuration changes through [Helm](../configure/helm.md).

## Project and database

| Kind | kubectl resource | Responsibility |
| --- | --- | --- |
| [Project](../architecture.md) | `projects` | Shared configuration, database bootstrap, credentials and synchronization |
| [SingleDatabase](../configure/postgres.md) | `singledatabases` | Managed Postgres StatefulSet, Service and storage |
| [ExternalDatabase](../configure/external-database.md) | `externaldatabases` | Connection settings and password reference for an existing database |

## Services

| Kind | kubectl resource | Responsibility |
| --- | --- | --- |
| [Envoy](../configure/ingress.md) | `envoys` | HTTP gateway and Studio authentication |
| [Studio](../configure/access.md) | `studios` | Dashboard and persistent snippets |
| [Auth](../configure/email.md) | `auths` | User sign-in and identity providers |
| [Rest](../configure/data-api.md) | `rests` | PostgREST Data API |
| Meta | `metas` | Database metadata and management API used by Studio |
| [Realtime](../configure/data-api.md#check-realtime) | `realtimes` | Realtime connections and change feeds |
| [Supavisor](../configure/supavisor.md) | `supavisors` | Session and transaction connection pools |
| [Storage](../configure/s3.md) | `storages` | Object storage API and backend |
| [EdgeRuntime](../configure/functions.md) | `edgeruntimes` | Function execution, routing and imports |
| [Analytics](../configure/analytics.md) | `analytics` | Logflare ingestion and queries |
| [Vector](../configure/analytics.md) | `vectors` | Per-project log collection on cluster nodes |

## Inspect installed resources

```bash
kubectl api-resources --api-group=core.supabase.io
kubectl -n supabase get projects.core.supabase.io
kubectl -n supabase describe envoys.core.supabase.io supabase
```

The `Ready` condition describes one resource. Check its reason and message, then inspect the related [workload and events](../operate/monitoring.md).
