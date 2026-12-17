# Secrets

The Operator creates Secrets in the project namespace as it reconciles each [custom resource](custom-resources.md). The names below assume a release named `supabase-project` with the default naming settings. If you customize names, use the owning resource's name as the prefix.

## Project credentials

The `Project` owns two Secrets. Use [API Keys](../guides/api-keys.md) to retrieve the key an application needs.

| Secret | Data keys | Used for |
| --- | --- | --- |
| `supabase-project-jwt` | `publishable-key`, `secret-key` | Client and server API access, respectively |
| `supabase-project-jwt` | `anon-key`, `service-key` | Legacy JWT-based API keys |
| `supabase-project-jwt` | `anon-key-asymmetric`, `service-key-asymmetric` | Internal tokens used by Envoy |
| `supabase-project-jwt` | `jwt-secret`, `jwt-keys`, `jwt-jwks` | Signing and verification by project services |
| `supabase-project-keys` | `crypto-key` | Studio and Meta encryption |
| `supabase-project-keys` | `secret-key-base`, `vault-enc-key` | Realtime and Supavisor share the secret key base. Supavisor uses the vault key. |
| `supabase-project-keys` | `realtime-db-enc-key`, `realtime-release-cookie` | Realtime encryption and cluster communication |

!!! warning "Keep signing material private"

    The internal `jwt-jwks` value includes a symmetric key. Never publish it or copy the entire Secret into a client application.

## Database and component credentials

Each of these Secrets exists only when the corresponding resource is in use.

| Secret | Data keys | Purpose |
| --- | --- | --- |
| `supabase-project-postgres-auth` | `password` | Password for [managed Postgres](../guides/accessing-postgres.md) |
| `supabase-project-envoy-auth` | `username`, `password` | HTTP Basic authentication for Studio through Envoy |
| `supabase-project-storage-auth` | `accessKeyId`, `accessKeySecret` | Credentials for clients of the Storage S3-compatible API |
| `supabase-project-supavisor-auth` | `database-url` | Supavisor's internal connection to `_supabase` |
| `supabase-project-analytics-auth` | `public-access-token`, `private-access-token`, `url` | Log ingestion, queries, and the Analytics database connection |

The Operator preserves existing generated credentials during normal reconciliation and updates derived database URLs when connection details change. Deleting a Secret can invalidate credentials or make encrypted data inaccessible. Back up Secrets securely alongside your data.

## Secrets you provide

Create these in the project namespace before applying the configuration that references them.

| Use case | Reference |
| --- | --- |
| [External database](../guides/external-database.md) | `externalDatabase.passwordRef.name` and `externalDatabase.passwordRef.key` |
| [SMTP and OAuth](../guides/configure-auth.md) | `valueFrom.secretKeyRef` in `auth.config` |
| [S3 backend](../guides/s3-storage.md) | `valueFrom.secretKeyRef` in `storage.config` for your provider's access keys |
| [Ingress TLS](../guides/ingress-and-https.md) | `ingress.tls[].secretName` |

List Secret names or inspect the keys in a specific Secret without printing their values.

```bash
kubectl -n supabase-project get secrets
kubectl -n supabase-project describe secret supabase-project-jwt
```
