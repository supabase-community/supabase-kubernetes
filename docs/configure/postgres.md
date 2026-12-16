# Managed Postgres

The project chart provisions a SingleDatabase by default. It runs a single Postgres instance with a 20 GiB [persistent volume](volumes.md). A cluster with several worker nodes still has one database instance.

## Check initialization

```bash
kubectl -n supabase get singledatabases,projects,jobs,pvc
kubectl -n supabase describe project supabase
```

The Project tracks the database target it has initialized. With `project.bootstrap.enable` enabled, the Operator runs setup for a new target before synchronizing JWT settings and role passwords. Keep application schema changes in your own database deployment process.

## Connect directly

Use a private connection for administration. Forward the database Service in one terminal.

```bash
kubectl -n supabase port-forward svc/supabase-postgres 54322:5432
```

In another terminal, use `psql` to verify the database and connected role.

```bash
psql -h 127.0.0.1 -p 54322 -U postgres -d postgres \
  -c 'select current_database(), current_user'
```

??? info "Where is the database password?"
    The managed database stores it in the project namespace. A port-forward may use local authentication rules. Other clients and the pooler can still require the password.

    ```bash
    kubectl -n supabase get secret supabase-postgres-auth \
      -o go-template='{{.data.password | base64decode}}{{"\n"}}'
    ```

In-cluster clients can use `supabase-postgres.supabase.svc:5432`. Give applications a role with just the permissions they need. For many short connections, use [Supavisor](supavisor.md).
