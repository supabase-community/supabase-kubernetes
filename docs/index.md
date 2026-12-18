# Getting Started

<figure markdown="span">
![Supabase and Kubernetes](assets/light-banner.png#only-light){ width="720" }
![Supabase and Kubernetes](assets/dark-banner.png#only-dark){ width="720" }
</figure>

Run Supabase on your own Kubernetes cluster with the Supabase Kubernetes Operator and Helm. You choose where your data lives, how services connect to your network, and when to roll out updates.

## Deploy Supabase

Install the `supabase-operator` chart once per cluster. Then use the `supabase-project` chart to deploy each project as a separate Helm release.

[Deploy with Helm](quick-start.md) to create your first project and open Supabase Studio.

## How it works

You can run multiple projects in the same cluster, each in its own namespace. The Operator provisions Postgres by default, generates credentials, and keeps each project's services in sync with its configuration.

See [Architecture](reference/architecture.md) for how the Operator manages a project and how its services communicate.

## Your responsibilities when self-hosting

- Maintain the cluster and plan for capacity.
- Secure the deployment and control access.
- Maintain Postgres.
- Back up data and test recovery.
- Monitor service health and availability.
- Plan and apply software updates.

## Support and community

Supabase Kubernetes is a community-maintained project in early development. Visit the [GitHub repository](https://github.com/supabase-community/supabase-kubernetes) to contribute or [browse and report issues](https://github.com/supabase-community/supabase-kubernetes/issues).
