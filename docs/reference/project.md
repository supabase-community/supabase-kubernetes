# Project Helm chart

Install `supabase-project` once per project. The chart defines which services the Operator should run. Use [Helm configuration](../configure/helm.md) to inspect defaults for your installed version and apply overrides.

## Project settings

| Value | Default | Purpose |
| --- | --- | --- |
| `fullnameOverride` | Unset | Base name used for project resources. The Quick start sets `supabase`. |
| `project.publicUrl` | `http://localhost:8000` | [Gateway address](../configure/urls.md) |
| `project.jwtExpSec` | `3600` | JWT expiry in seconds |
| `project.bootstrap.enable` | `true` | Initialize the referenced database |
| `project.bootstrap.pod` | `{}` | Bootstrap Job Pod overrides |
| `project.postgrest.schemas` | `public,graphql_public` | [Exposed schemas](../configure/data-api.md) |
| `project.postgrest.maxRows` | `1000` | Row limit per response |
| `project.postgrest.extraSearchPath` | `public` | Additional schema search path |
| `ingress.enable` | `false` | Route traffic through [Ingress](../configure/ingress.md) |
| `ingress.host` | Empty | Required hostname when Ingress is enabled |
| `ingress.tls` | `[]` | Hosts and certificate Secret references |

## Database and storage

| Value | Default | Purpose |
| --- | --- | --- |
| `singleDatabase.replicas` | `1` | Run or [pause](../operate/scaling.md) the managed database |
| `singleDatabase.storage` | `20Gi` | Database PVC settings |
| `externalDatabase.enable` | `false` | Select an [existing database](../configure/external-database.md) in place of managed Postgres |
| `externalDatabase.host` | Empty | External database hostname |
| `externalDatabase.port` | `5432` | Postgres port |
| `externalDatabase.dbName` | `postgres` | Database name |
| `externalDatabase.user` | `postgres` | Login role |
| `externalDatabase.passwordRef` | Empty name, key `password` | Secret in the release namespace |
| `storage.storage` | `5Gi` | Local object storage claim |
| `studio.storage` | `1Gi` | Studio snippets claim |

## Components

The chart enables `auth`, `rest`, `meta`, `realtime`, `supavisor`, `storage`, `studio`, `envoy` and `edgeRuntime` by default. [Analytics and Vector](../configure/analytics.md) are opt-in.

| Setting | Example | Use |
| --- | --- | --- |
| `enable` | `analytics.enable` | Create or remove a component |
| `replicas` | `rest.replicas` | Set the instance count where supported |
| `config` | `auth.config` | Environment variable list, including Secret references |
| `pod` | `edgeRuntime.pod` | Override selected Pod fields |
| `service` | `envoy.service` | Customize Service metadata and spec where supported |

!!! warning "Review changes to lists and persistent components"
    The default `extraObjects` list provides the [hello function](../configure/functions.md). Keep its mounts consistent when changing that list. Disabling a component removes its resource and can remove owned data.

[Browse the project values on GitHub :lucide-arrow-up-right:](https://github.com/supabase-community/supabase-kubernetes/blob/main/charts/supabase-project/values.yaml)
