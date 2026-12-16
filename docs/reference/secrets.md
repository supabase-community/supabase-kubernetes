# Secrets and credentials

The tables use the names from the [Quick start](../quick-start.md). To see Secret names and types without printing values, run `kubectl -n supabase get secrets`.

## User-facing credentials

| Secret | Data keys | Use |
| --- | --- | --- |
| `supabase-envoy-auth` | `username`, `password` | [Studio login](../configure/access.md#open-studio) |
| `supabase-postgres-auth` | `password` | [Managed Postgres](../configure/postgres.md) and pooled connections |
| `supabase-jwt` | `publishable-key` | Client application access |
| `supabase-jwt` | `secret-key` | Privileged server access |

The JWT Secret also holds signing material, a public key set and legacy `anon-key` and `service-key` credentials. Retrieve [only the key you need](../configure/access.md#connect-an-application). Read the [Supabase API key guide](https://supabase.com/docs/guides/getting-started/api-keys) before distributing credentials.

!!! danger "Limit access to the entire Secret"
    A user who can read `supabase-jwt` can retrieve its privileged keys too. Give client applications only the publishable key and enforce grants and RLS on the database.

## Internal credentials

| Secret | Purpose |
| --- | --- |
| `supabase-keys` | Shared application secrets, encryption keys and the Realtime distribution cookie |
| `supabase-storage-auth` | Storage access keys for the S3 protocol |
| `supabase-supavisor-auth` | Pooler database connection URL |
| `supabase-analytics-auth` | Analytics tokens and database connection when Analytics is enabled |

Keep encryption material with your [recovery plan](../operate/backups.md). Follow the [rotation guide](../operate/rotation.md) for supported credential changes.

## Secrets you supply

Use the project namespace for [external Postgres](../configure/external-database.md), [SMTP](../configure/email.md), [OAuth](../configure/oauth.md), [bucket credentials](../configure/s3.md) and [TLS](../configure/ingress.md). A Secret referenced by the chart must exist before its consumers can start.
