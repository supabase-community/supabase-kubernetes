# Use an External Database

Connect a new project to a fresh, dedicated Supabase-compatible Postgres instance that you manage outside the Operator.

!!! danger "The Operator changes the database"
    Project synchronization changes database role passwords and JWT settings. The password sync Job runs `DROP SCHEMA _supavisor CASCADE` in `_supabase` and recreates the schema. These Jobs still run when `project.bootstrap.enable` is `false`.

    Never point the project at a shared instance. Switching an existing release to `externalDatabase.enable` removes its managed `SingleDatabase` and can delete its PVC. Helm does not migrate the data.

## Check compatibility

Install the [Operator](../quick-start.md#install-the-operator) first. Verify that the database accepts connections from the project namespace. Back up any existing data and credentials before proceeding.

The instance must provide the Supabase roles and extensions expected by `SingleDatabase`, including `supabase_admin` and `pg_net`. The connection user needs permission to create the internal database, manage schemas, and alter roles. Review the [bootstrap SQL](https://github.com/supabase-community/supabase-kubernetes/tree/main/internal/assets/db) and [synchronization scripts](https://github.com/supabase-community/supabase-kubernetes/tree/main/internal/assets/scripts) against your database permissions.

## Configure the project

1. Store the connection user's password in a protected file named `postgres-password` without a trailing newline. Create the namespace if needed, then create the Secret.

    ```bash
    kubectl create namespace supabase-project
    kubectl -n supabase-project create secret generic external-postgres \
      --from-file=password=./postgres-password
    ```

2. Save these values as `project-values.yaml`. Replace the host and check the port and user. The sync Jobs expect the `postgres` and `_supabase` databases. Leave bootstrap enabled so it can initialize `_supabase`.

    ```yaml title="project-values.yaml"
    --8<-- "external-database.yaml"
    ```

3. Follow [Deploy a project](../quick-start.md#deploy-a-project) and add `-f project-values.yaml` to the project install command. Helm creates an `ExternalDatabase` and points the `Project` at it.

## Verify the connection

Check the database reference and wait for the Project Jobs to finish.

```bash
kubectl -n supabase-project get externaldatabases,projects,jobs
kubectl -n supabase-project wait --for=condition=Ready project/supabase-project --timeout=20m
```

`ExternalDatabase` reports `Ready=True` once the password Secret and key resolve. It does not test connectivity. Check [Project Job failures](troubleshooting.md) if the Project stays unready. Once Supavisor is ready, [run a pooled query](accessing-postgres.md) using `external-postgres` as the password Secret.
