# Getting help

The Supabase Kubernetes Operator is maintained by the community. It does not receive official support from Supabase.

## Where to ask

| Topic | Destination |
| --- | --- |
| Operator, chart or Kubernetes integration issue | [Report a bug](https://github.com/supabase-community/supabase-kubernetes/issues/new?template=01_BUG_REPORT.md) |
| Missing example or confusing step | [Suggest a documentation improvement](https://github.com/supabase-community/supabase-kubernetes/issues/new?template=03_DOCUMENTATION.md) |
| Feature proposal | [Request a feature](https://github.com/supabase-community/supabase-kubernetes/issues/new?template=02_FEATURE_REQUEST.md) |
| General Supabase usage | [Supabase documentation](https://supabase.com/docs) and [Discussions](https://github.com/supabase/supabase/discussions) |

If you can reproduce a problem with the upstream self-hosted deployment, [report it upstream](https://github.com/supabase/supabase/issues) and link the two issues.

## Include a reproducible example

Start with [Troubleshooting](../operate/troubleshooting.md). Include the Kubernetes, Helm and chart versions, the failing step, what you expected and the smallest set of overrides that reproduces it.

!!! warning "Sanitize the report"
    Remove passwords, tokens, connection strings, private URLs and user data from logs and examples. Never attach a kubeconfig or a full Secret.
