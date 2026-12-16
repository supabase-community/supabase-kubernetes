# Analytics and logs

Analytics provides log search in Studio. Vector collects Kubernetes logs for a project and forwards them to Analytics. Both are off by default.

## Enable collection

Check that cluster policy permits a DaemonSet with access to node logs. Consider retention, sensitive fields and database capacity before enabling ingestion.

```yaml title="values.yaml"
analytics:
  enable: true
vector:
  enable: true
```

The chart requires Analytics whenever Vector is enabled. [Apply changes](helm.md#apply-changes), then check that the collector runs on the expected nodes.

```bash
kubectl -n supabase get analytics,vectors,daemonsets
kubectl -n supabase get pods -o wide
```

Send an API request and look for recent activity in Studio. If the collector is missing, inspect DaemonSet events and admission policy. For controller metrics, see [Monitoring](../operate/monitoring.md).

## Stop collection

Set `vector.enable` to `false` and apply the change. Keep Analytics enabled if you still need to query previous logs. Stopping collection does not set a retention policy.
