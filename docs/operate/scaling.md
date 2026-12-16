# Scaling and resources

## Scale an application service

Check current usage and saturation first. If your cluster provides the Metrics API, run `kubectl -n supabase top pods --containers`. For a busy REST API, try an additional PostgREST replica and measure latency and database connections under the same load.

```yaml title="values.yaml"
rest:
  replicas: 2
```

[Apply the project values](../configure/helm.md#apply-changes), then inspect the rollout and endpoints.

```bash
kubectl -n supabase rollout status deployment/supabase-rest
kubectl -n supabase get deployment supabase-rest
kubectl -n supabase get endpointslices -l kubernetes.io/service-name=supabase-rest
```

Check the available replica count and repeat the [REST check](../configure/access.md). Adjust [requests and limits](../configure/workloads.md) if Pods are pending or running out of memory.

## Know the limits

| Workload | Constraint |
| --- | --- |
| Managed Postgres | `singleDatabase.replicas` accepts only `0` and `1`. Plan availability separately. |
| Storage and Studio | Consider shared data access and volume attachment limits before adding replicas. |
| Edge Runtime | Each replica needs the same functions and access to its dependencies. The chart sets a 2 GiB container memory limit. |
| Supavisor and Vector | Supavisor uses pool settings. Vector runs as a DaemonSet on eligible nodes. Neither has a chart replica setting. |

## Pause managed Postgres

Schedule downtime and stop writers. Scale dependent services that support replicas to zero first. Apply that change and verify traffic has stopped. Then set `singleDatabase.replicas: 0` and apply again.

The claim stays in place and the database reports `Ready=False`. Dependent components can stop reconciling. To resume, restore the database to `1` first, wait for database and Project readiness, then restore service replicas and check connectivity.
