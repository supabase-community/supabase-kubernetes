# Persistent volumes

The default project uses three separate claims. Choose the StorageClass and capacity **before** installing a project.

| Helm value | Default | Stores |
| --- | --- | --- |
| `singleDatabase.storage` | 20 GiB | Postgres data |
| `storage.storage` | 5 GiB | Storage files with the local backend |
| `studio.storage` | 1 GiB | Studio snippets |

## Select a storage class

Run `kubectl get storageclass`. If there is no default, replace `fast-rwo` with a class available in your cluster. The chart requests `ReadWriteOnce` access for each claim.

```yaml title="values.yaml"
fullnameOverride: supabase
singleDatabase:
  storage:
    storageClassName: fast-rwo
    resources:
      requests:
        storage: 50Gi
storage:
  storage:
    storageClassName: fast-rwo
studio:
  storage:
    storageClassName: fast-rwo
```

Use `-f values.yaml` in place of `--set fullnameOverride=supabase` in the [project installation](../quick-start.md#2-install-the-project). Check `kubectl -n supabase get pvc` for the requested sizes and `Bound` status.

## Change capacity

[Back up the data](../operate/backups.md) first. Check that your StorageClass permits expansion and your driver supports it. Increase the request in the existing values, [apply changes](helm.md#apply-changes) and inspect claim capacity and events.

!!! warning "Plan data moves separately"
    Shrinking a claim or switching storage classes requires a migration. Review [Kubernetes volume reclaim policies](https://kubernetes.io/docs/concepts/storage/persistent-volumes/) before replacing a claim. Switching to [object storage](s3.md) also requires transferring existing files.
