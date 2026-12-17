# Helm

Install [both charts](../quick-start.md) at the same version. Each chart has its own release and values file.

| Chart | OCI reference | Scope |
| --- | --- | --- |
| Operator | `oci://ghcr.io/supabase-community/charts/supabase-operator` | Once per cluster |
| Project | `oci://ghcr.io/supabase-community/charts/supabase-project` | Once per project |

## Versions

Check the `CHART` column for each release. Use the numeric version after the chart name for `--version`. Git tags and the default Operator image tag include a leading `v`.

```bash
helm list -n supabase-operator
helm list -n supabase-project
kubectl -n supabase-operator get deployment supabase-operator-controller-manager \
  -o jsonpath='{.spec.template.spec.containers[?(@.name=="manager")].image}{"\n"}'
```

Select the documentation version matching your release. The `latest` documentation tracks the `main` branch and may include unreleased changes. See [Update Your Deployment](../guides/updating.md) to move to another release.

## Operator chart

The [Operator values](https://github.com/supabase-community/supabase-kubernetes/blob/main/charts/supabase-operator/values.yaml) control the manager and its cluster-wide installation.

| Value | Default | Purpose |
| --- | --- | --- |
| `manager.replicas` | `1` | Number of manager Pods |
| `manager.image.repository` | `ghcr.io/supabase-community/supabase-operator` | Manager image |
| `manager.image.tag` | `null` | Uses `v` followed by the chart version |
| `manager.args` | `["--leader-elect"]` | Additional manager arguments, including the [cluster domain](../configuration.md#configure-the-operator) |
| `manager.resources` | Requests `10m` CPU and `64Mi` memory, limits `500m` and `128Mi` | Manager resource budget |
| `crd.enable` | `true` | Install and update the CRDs as chart templates |
| `crd.keep` | `true` | Retain CRDs when uninstalling the Operator |
| `metrics.enable`, `metrics.port` | `true`, `8443` | Expose the authenticated HTTPS metrics endpoint |
| `prometheus.enable` | `false` | Create a ServiceMonitor. Requires metrics and the ServiceMonitor CRD. |
| `certManager.enable` | `false` | Configure the ServiceMonitor to use an existing `metrics-server-cert` Secret for TLS |

### Monitoring

Give the scraper permission to read `/metrics`. The default ServiceMonitor configuration skips server certificate verification. With `certManager.enable`, provision the certificate and CA material separately. This setting only affects the monitor's TLS configuration. For public HTTPS, use [Ingress and HTTPS](../guides/ingress-and-https.md).

## Project chart

The [project values](https://github.com/supabase-community/supabase-kubernetes/blob/main/charts/supabase-project/values.yaml) control the custom resources in one namespace. The chart fills in `databaseRef` and `projectRef` automatically.

| Value | Default | Purpose |
| --- | --- | --- |
| `project.publicUrl` | `http://localhost:8000` | Public gateway URL |
| `project.jwtExpSec` | `3600` | JWT lifetime in seconds |
| `project.bootstrap.enable` | `true` | Initialize the database for the project |
| `project.postgrest.schemas` | `public,graphql_public` | Comma-separated exposed schemas |
| `project.postgrest.maxRows` | `1000` | Maximum rows returned |
| `project.postgrest.extraSearchPath` | `public` | Additional schemas in the search path |
| `externalDatabase.enable` | `false` | Use an [existing database](../guides/external-database.md) instead of provisioning Postgres |
| `singleDatabase.replicas` | `1` | Run one Postgres instance or set to `0` to stop it |
| `ingress.enable` | `false` | Route one host to Envoy. Requires `ingress.host` and `envoy.enable`. |
| `analytics.enable`, `vector.enable` | `false` | Enable [log analytics and collection](../configuration.md#enable-logs-and-analytics) |

`auth`, `rest`, `realtime`, `meta`, `envoy`, `edgeRuntime`, `storage`, `studio`, and `supavisor` are enabled by default. Each component's `enable` flag controls whether Helm renders its [custom resource](custom-resources.md). See [Configuration](../configuration.md) for workload and storage settings.

## Shared values

Both charts accept `nameOverride` for the chart name and `fullnameOverride` for the resource base name. By default, Helm uses the release name if it contains the chart name and otherwise appends the chart name. Changing the base name can replace resources and their data.

`extraObjects` accepts a list or map of manifest strings evaluated as Helm templates. Only use trusted input. The Operator chart starts with an empty list. The project chart uses this field for the [sample function](../guides/edge-functions.md).
