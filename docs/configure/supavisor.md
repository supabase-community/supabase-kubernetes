# Connection pooling

Use Supavisor to share database connections. The pooler uses the project name as its tenant ID by default. A client logs in as `<role>.<tenant-id>`.

## Choose a connection mode

Forward both ports in one terminal. In a second terminal, retrieve the [managed database password](postgres.md#connect-directly) and run the command for your mode.

```bash
kubectl -n supabase port-forward svc/supabase-supavisor 15432:5432 16543:6543
```

=== "Session"

    Use a dedicated connection for the lifetime of the session, for example when using temporary tables across transactions.

    ```bash
    psql -h 127.0.0.1 -p 15432 -U postgres.supabase -d postgres -W
    ```

    In the cluster use `supabase-supavisor.supabase.svc:5432`.

=== "Transaction"

    Return the connection to the pool after each transaction. Disable prepared statements in clients that rely on session state.

    ```bash
    psql -h 127.0.0.1 -p 16543 -U postgres.supabase -d postgres -W
    ```

    In the cluster use `supabase-supavisor.supabase.svc:6543`.

Run `select current_user` to confirm the selected database role.

## Tune the pool

Edit `supavisor.config` in the [project values](helm.md). Keep pool capacity within the Postgres connection budget, leaving room for Supabase services and administrative access.

| Variable | Default | Purpose |
| --- | --- | --- |
| `POOLER_TENANT_ID` | Project name | Suffix for client usernames |
| `POOLER_DEFAULT_POOL_SIZE` | `20` | Default pool size |
| `POOLER_MAX_CLIENT_CONN` | `100` | Client connection limit |
| `DB_POOL_SIZE` | `5` | Pool for Supavisor's own database access |

After a tenant change, update connection strings and test both modes.
