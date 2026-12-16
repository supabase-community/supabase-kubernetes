# Operator Helm chart

Install `supabase-operator` once per cluster. It creates the controller, cluster permissions, CRDs and optional monitoring resources. Use the [Quick start](../quick-start.md) for installation.

## Controller

| Value | Default | Purpose |
| --- | --- | --- |
| `manager.replicas` | `1` | Controller Pods |
| `manager.image.repository` | `ghcr.io/supabase-community/supabase-operator` | Container repository |
| `manager.image.tag` | `null` | Defaults to `v` followed by the chart version |
| `manager.image.pullPolicy` | `IfNotPresent` | Image pull policy |
| `manager.args` | `[--leader-elect]` | Keep leader election enabled with multiple replicas |
| `manager.env` | `[]` | Container environment variables |
| `manager.envOverrides` | `{}` | Values overriding matching names in `manager.env` |
| `manager.resources.requests` | `10m` CPU, `64Mi` memory | Resources reserved for the manager |
| `manager.resources.limits` | `500m` CPU, `128Mi` memory | Container limits |

Use `manager.nodeSelector`, `manager.affinity` and `manager.tolerations` for scheduling. Check the controller rollout after [applying Operator settings](../configure/helm.md#apply-changes).

## Cluster resources

| Value | Default | Purpose |
| --- | --- | --- |
| `crd.enable` | `true` | Install and update resource definitions |
| `crd.keep` | `true` | Retain CRDs when uninstalling the chart |
| `metrics.enable` | `true` | Serve authenticated controller metrics |
| `metrics.port` | `8443` | HTTPS metrics port |
| `prometheus.enable` | `false` | Create a ServiceMonitor for Prometheus Operator |
| `certManager.enable` | `false` | Select certificate-based TLS settings in the ServiceMonitor |
| `extraObjects` | `[]` | Additional resources templated with Helm |

See [monitoring](../operate/monitoring.md) for prerequisites and [uninstalling](../operate/uninstalling.md) for CRD retention.

[Browse the Operator values on GitHub :lucide-arrow-up-right:](https://github.com/supabase-community/supabase-kubernetes/blob/main/charts/supabase-operator/values.yaml)
