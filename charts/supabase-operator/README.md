# Supabase Operator

The Supabase Operator provisions Postgres, manages credentials, and keeps Supabase services in sync with your configuration. Install this chart once per Kubernetes cluster.

## Installation

Use the same version for the `supabase-operator` and `supabase-project` charts.

<!-- x-release-please-start-version -->

```bash
helm install supabase-operator \
  oci://ghcr.io/supabase-community/charts/supabase-operator \
  --version 0.8.6 \
  --namespace supabase-operator --create-namespace \
  --wait --timeout 5m
```

<!-- x-release-please-end -->

## Documentation

Follow the [Helm installation guide](https://supabase-community.github.io/supabase-kubernetes/quick-start/) to verify the Operator installation and deploy your first project.
