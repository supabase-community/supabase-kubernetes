# Backups and recovery

The Operator does not schedule backups or configure point-in-time recovery. Choose a backup system and retention window that match your recovery objectives. Assign someone to review failed backups and test restores.

## Inventory the project

```bash
helm list -n supabase
helm list -n supabase-operator
kubectl -n supabase get pvc,secrets
kubectl get pv
```

Record which volumes belong to this project. Keep recovery material outside the failure domain of the cluster.

| Data | What to preserve |
| --- | --- |
| Postgres | A consistent database backup, roles, extensions and any encryption material required by the database |
| Storage | Objects in the file volume or external bucket, coordinated with the database metadata |
| Studio and functions | Snippet volume, function sources, Git revision and runtime settings |
| Identity | [Project keys](../reference/secrets.md), signing keys, database credentials and external provider secrets in protected storage |
| Configuration | Both chart versions, Helm values, DNS settings and certificate configuration |

!!! warning "A volume can contain an active database"
    Use a Postgres-aware backup method or a consistent snapshot procedure. A file copy of a running database can be unusable. See [PostgreSQL backup methods](https://www.postgresql.org/docs/current/backup.html).

## Rehearse recovery

1. Choose a recovery point shared by the database and objects. Isolate a test namespace or cluster from live traffic, outgoing email and production databases.
2. Prepare compatible versions and fresh storage. Restore the database using your backup tool's procedure. Coordinate key restoration with the Operator before consumers start.
3. Restore the matching objects, snippets, function code and configuration. Review [bootstrap and synchronization](../configure/external-database.md) before connecting a restored database.
4. Compare known records and object checksums. Test sign-in, a private API query, file download and function invocation.
5. Record the last recovered transaction and elapsed time. Resolve discrepancies before switching traffic.

A Helm reinstall alone cannot recover a previous database, reattach arbitrary retained volumes or reconstruct encryption keys.
