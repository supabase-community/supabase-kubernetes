# External Postgres

Use an existing **Supabase-compatible** database for a new project when you manage Postgres separately. Check required roles, extensions, network access and permissions against the [database setup scripts](https://github.com/supabase-community/supabase-kubernetes/tree/main/internal/assets/db) for your version.

!!! danger "Plan the change before installation"
    Enabling an external database removes the managed SingleDatabase from the rendered release. Switching an existing project can delete its PVC and does not transfer data. [Back up and rehearse recovery](../operate/backups.md) before any migration.

## Prepare a new project

Install the Operator first. Create the project namespace if needed and store the password from a protected file without a trailing newline.

```bash
kubectl create namespace supabase
kubectl -n supabase create secret generic external-postgres \
  --from-file=password=./postgres-password
```

Set `fullnameOverride: supabase` and merge the chart example below into `values.yaml`. Replace the host and connection details.

```yaml title="external-database.yaml"
--8<-- "external-database.yaml"
```

!!! warning "Database writes"
    ExternalDatabase resolves a Secret. The Project can still modify the database through bootstrap and synchronization Jobs. Setting `project.bootstrap.enable: false` skips bootstrap only. Test with a disposable compatible database first.

## Install and check

Use the same `SUPABASE_VERSION` as the [Operator](../quick-start.md).

```bash
helm install supabase oci://ghcr.io/supabase-community/charts/supabase-project \
  -n supabase --version "$SUPABASE_VERSION" -f values.yaml
kubectl -n supabase get externaldatabases,projects,jobs
```

`ExternalDatabase Ready=True` confirms the password reference resolved. Check Project readiness and test an application query to verify connectivity. Your database provider handles capacity, availability and backups.
