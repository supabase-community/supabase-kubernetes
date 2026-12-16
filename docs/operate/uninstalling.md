# Uninstalling

!!! danger "Project removal can destroy data"
    Uninstalling deletes project resources and can remove owned workloads, Secrets and PVCs. A volume with a `Delete` reclaim policy can lose its backing storage. Verify [backups](backups.md) and recovery before continuing.

## Check the target

```bash
kubectl config current-context
helm list -n supabase
kubectl -n supabase get pvc
kubectl get pv
```

Match each claim to its volume and [reclaim policy](https://kubernetes.io/docs/concepts/storage/persistent-volumes/#reclaiming). Inventory external databases, buckets and credentials separately. Stop writes and remove application traffic.

## Remove one project

Keep the Operator running during project removal.

```bash
helm uninstall supabase --namespace supabase
kubectl -n supabase get projects,pods,pvc
```

Check that retained data and unrelated resources are accounted for. The namespace may contain other releases or Secrets.

## Remove the Operator

Check the entire cluster. If any project remains, keep the Operator installed.

```bash
kubectl get projects.core.supabase.io --all-namespaces
```

Confirm `crd.keep` is still enabled in your operator values and no remaining resources need reconciliation. Then remove the controller.

```bash
helm uninstall supabase-operator --namespace supabase-operator
```

The default chart retains CRDs. Removing a CRD deletes its custom resources across all namespaces.
