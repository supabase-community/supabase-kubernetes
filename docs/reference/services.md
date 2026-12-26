# Services

Use Envoy as the entry point for Studio and HTTP APIs. Use Postgres or Supavisor for database connections. All project Services default to `ClusterIP`.

The tables assume the release and namespace are both named `supabase-project`. The Operator derives Service names from their owning [custom resources](custom-resources.md). Check the actual names and ports if you override defaults.

```bash
kubectl -n supabase-project get services
```

## Gateway and HTTP APIs

The optional [Ingress](../guides/ingress-and-https.md) sends all paths on one host to the `envoy` port of `supabase-project-envoy`. Envoy routes requests to the enabled components. The ports below are internal Service ports.

| Service | Port | Route through Envoy |
| --- | ---: | --- |
| `supabase-project-envoy` | 8000 | Gateway for all routes below |
| `supabase-project-studio` | 3000 | `/` |
| `supabase-project-auth` | 9999 | `/auth/v1/` |
| `supabase-project-rest` | 3000 | `/rest/v1/` and `/graphql/v1` |
| `supabase-project-realtime` | 4000 | `/realtime/v1/` |
| `supabase-project-storage` | 5000 | `/storage/v1/` |
| `supabase-project-edge-runtime` | 9000 | `/functions/v1/` |
| `supabase-project-meta` | 8080 | `/pg/` |

Keep the default ports available when customizing a Service. Envoy uses those ports to reach its backends. Connecting directly to a backend bypasses gateway checks, including Studio's HTTP Basic authentication.

## Database connections

| Service | Port | Connection |
| --- | ---: | --- |
| `supabase-project-postgres` | 5432 | Direct connection to `SingleDatabase` |
| `supabase-project-supavisor` | 5432 | Session pool |
| `supabase-project-supavisor` | 6543 | Transaction pool |

An `ExternalDatabase` uses its configured host and port without creating a Postgres Service. See [Accessing Postgres](../guides/accessing-postgres.md) for connection examples.

## Logs and metrics

When enabled, Analytics serves log ingestion and queries on `supabase-project-analytics` port `4000`. Vector sends logs to Analytics and has no Service.

The Operator chart exposes controller metrics separately. By default, the `supabase-operator` release in the `supabase-operator` namespace serves `/metrics` over HTTPS on `supabase-operator-controller-manager-metrics-service` port `8443`. Access requires authorization.
