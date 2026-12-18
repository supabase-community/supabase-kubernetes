# Accessing Postgres

Connect to the managed database from [Deploy with Helm](../quick-start.md) directly or through Supavisor. Both options work from a Pod or from your workstation.

## Choose a connection

| Connection | Use it for | Port | Username |
| --- | --- | --- | --- |
| Direct | Migrations and backups | `5432` | `postgres` |
| Session pooler | Session state such as `LISTEN` or prepared statements | `5432` | `postgres.supabase-project` |
| Transaction pooler | Short transactions across many clients | `6543` | `postgres.supabase-project` |

In transaction mode, Supavisor can assign a different connection after each transaction. Disable prepared statements in your client and avoid relying on session state between transactions.

Supavisor uses the project name as its tenant ID by default. If you set `POOLER_TENANT_ID` in `supavisor.config`, use that value after `postgres.` in the pooled username.

## Connect from inside the cluster

Set the database to `postgres` and use the port for your connection mode. For a Pod in another namespace, use the full [Service](../reference/services.md#database-connections) DNS name.

- **Direct** connections use `supabase-project-postgres.supabase-project.svc.cluster.local`.
- **Pooled** connections use `supabase-project-supavisor.supabase-project.svc.cluster.local` for both modes.

In the `supabase-project` namespace, the short names `supabase-project-postgres` and `supabase-project-supavisor` also work. If your cluster uses a [custom DNS domain](../configuration.md#configure-the-operator), replace `cluster.local` with that domain.

Use a dedicated database role with the permissions your application needs. For example, a role named `app` connects as `app` directly or `app.supabase-project` through Supavisor.

## Connect with psql

1. On your workstation, forward the Service for your connection. Leave this terminal open.

    === "Direct"

        ```bash
        kubectl -n supabase-project port-forward service/supabase-project-postgres 15432:5432
        ```

    === "Supavisor"

        ```bash
        kubectl -n supabase-project port-forward service/supabase-project-supavisor 15432:5432 16543:6543
        ```

2. In a second terminal, read the password from the database Secret. This requires permission to read `supabase-project-postgres-auth`.

    ```bash
    POSTGRES_PASSWORD=$(kubectl -n supabase-project get secret supabase-project-postgres-auth \
      -o go-template='{{ .data.password | base64decode }}')
    ```

3. Run a query using the matching local port and username.

    === "Direct"

        ```bash
        PGPASSWORD="$POSTGRES_PASSWORD" psql -h 127.0.0.1 -p 15432 \
          -U postgres -d postgres -c 'SELECT current_database(), current_user'
        ```

    === "Session pooler"

        ```bash
        PGPASSWORD="$POSTGRES_PASSWORD" psql -h 127.0.0.1 -p 15432 \
          -U postgres.supabase-project -d postgres -c 'SELECT current_database(), current_user'
        ```

    === "Transaction pooler"

        ```bash
        PGPASSWORD="$POSTGRES_PASSWORD" psql -h 127.0.0.1 -p 16543 \
          -U postgres.supabase-project -d postgres -c 'SELECT current_database(), current_user'
        ```

The query should return `postgres` for both columns. Run `unset POSTGRES_PASSWORD` and stop the port-forward with Ctrl+C when you finish.

After [rotating the managed database password](rotate-credentials.md#rotate-the-postgres-password), read the updated Secret and open a fresh Supavisor connection. A direct port-forward can allow a local connection without checking the password.

For application connections, review [connection pooling and limits](https://supabase.com/docs/guides/database/connecting-to-postgres/pooling-and-limits).
