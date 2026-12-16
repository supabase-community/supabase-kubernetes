# Services and ports

The Quick start uses the `supabase` namespace and the base name `supabase`. In the cluster, use `<service>.supabase.svc` to connect from another namespace when network policy permits.

## Client connections

| Service | TCP port | Purpose |
| --- | --- | --- |
| `supabase-envoy` | `8000` | [Studio and APIs](../configure/access.md) over HTTP |
| `supabase-postgres` | `5432` | [Direct SQL](../configure/postgres.md) for managed Postgres |
| `supabase-supavisor` | `5432` | [Session pooling](../configure/supavisor.md) |
| `supabase-supavisor` | `6543` | Transaction pooling |

Use [HTTPS Ingress](../configure/ingress.md) for public HTTP traffic. Keep database connections on a private network.

## Internal services

Route application requests through Envoy. These internal ports help diagnose routing and readiness problems.

| Service | TCP port | Component |
| --- | --- | --- |
| `supabase-studio` | `3000` | Dashboard |
| `supabase-auth` | `9999` | Authentication |
| `supabase-rest` | `3000` | PostgREST |
| `supabase-meta` | `8080` | Postgres Meta |
| `supabase-realtime` | `4000` | Realtime |
| `supabase-storage` | `5000` | Storage API |
| `supabase-edge-runtime` | `9000` | Edge Functions |
| `supabase-analytics` | `4000` | Logflare when enabled |

Check the live Service and its ready backends if you changed names or ports.

```bash
kubectl -n supabase get services
kubectl -n supabase get endpointslices -l kubernetes.io/service-name=supabase-envoy
```
