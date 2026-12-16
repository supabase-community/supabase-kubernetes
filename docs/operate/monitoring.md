# Monitoring and health checks

Check the controller, the project and the service separately. A healthy controller can still be waiting for a database or a failed Job.

## Inspect the deployment

=== "Operator"

    ```bash
    kubectl -n supabase-operator rollout status deployment/supabase-operator-controller-manager
    kubectl -n supabase-operator logs deployment/supabase-operator-controller-manager \
      -c manager --since=10m
    ```

=== "Project"

    ```bash
    kubectl -n supabase get projects,singledatabases,externaldatabases
    kubectl -n supabase describe project supabase
    kubectl -n supabase get jobs,pvc,pods
    kubectl -n supabase get events --sort-by=.metadata.creationTimestamp
    ```

=== "Service"

    For an Auth issue, inspect the component condition and its recent logs.

    ```bash
    kubectl -n supabase describe auth.core.supabase.io supabase
    kubectl -n supabase logs deployment/supabase-auth -c auth --tail=100
    ```

Read the `Ready` condition's reason and message before restarting anything. Correlate the timestamps with rollout events and [troubleshoot by symptom](troubleshooting.md).

## Collect controller metrics

The [Operator chart](../reference/operator.md) exposes an RBAC-protected HTTPS endpoint at `/metrics` on port `8443` by default. If your cluster runs Prometheus Operator, check for `kubectl get crd servicemonitors.monitoring.coreos.com` first.

```yaml title="operator-values.yaml"
metrics:
  enable: true
prometheus:
  enable: true
```

[Apply the Operator settings](../configure/helm.md#apply-changes). Ensure Prometheus selects the ServiceMonitor and its namespace. Grant the scraping service account access to the chart's metrics reader role. Confirm the target is up in Prometheus.

!!! warning "Verify the metrics certificate"
    The default ServiceMonitor skips certificate verification. For production, configure a trusted serving certificate and matching trust settings. The chart's `certManager.enable` option expects certificate material in `metrics-server-cert`. Check that the serving endpoint uses the corresponding certificate.

## Test the user path

Check Studio through the public hostname, exercise a sign-in and read a permitted row from the API. These checks cover gateway routing and permissions that controller metrics cannot confirm.
