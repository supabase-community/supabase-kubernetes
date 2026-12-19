# Supabase Project

Deploy a Supabase project with managed Postgres by default. Use a separate Helm release and namespace for each project.

## Installation

Install the Supabase Operator first. If it's already installed, set `--version` to match the installed `supabase-operator` chart version.

<!-- x-release-please-start-version -->

```bash
helm install supabase-project \
  oci://ghcr.io/supabase-community/charts/supabase-project \
  --version 0.8.6 \
  --namespace supabase-project --create-namespace
```

<!-- x-release-please-end -->

## Documentation

The Operator continues setting up services after Helm finishes. Follow the [Helm installation guide](https://supabase-community.github.io/supabase-kubernetes/quick-start/) to verify the deployment and access Supabase Studio.
