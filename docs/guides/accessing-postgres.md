# Accessing Postgres

Use `psql` and `kubectl port-forward` to query the database from your workstation without exposing Postgres outside the cluster. These commands use the managed database from [Deploy with Helm](../quick-start.md).

## Choose a connection

| Connection | Use it for | Service port | Username |
| --- | --- | --- | --- |
| Direct | Migrations and backups | Postgres `5432` | `postgres` |
| Session pooler | Clients that need session state | Supavisor `5432` | `postgres.supabase-project` |
| Transaction pooler | Short transactions across many clients | Supavisor `6543` | `postgres.supabase-project` |

Supavisor uses the project name as its tenant ID by default. If you set `POOLER_TENANT_ID` in `supavisor.config`, use that value after `postgres.` in the pooled username.

## Connect with psql

1. Forward the [Service](../reference/services.md) for your connection. Leave this terminal open.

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

For application connections, review [connection pooling and limits](https://supabase.com/docs/guides/database/connecting-to-postgres/pooling-and-limits).
