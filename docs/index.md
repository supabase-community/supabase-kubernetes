---
hide:
  - toc
---

# Getting Started

![Supabase and Kubernetes](assets/light-banner.png#only-light)
![Supabase and Kubernetes](assets/dark-banner.png#only-dark)

Run Supabase on your Kubernetes cluster. Install the Operator once, then deploy a Helm release for each project. The Operator provisions Postgres, generates credentials, and keeps services in sync with your configuration.

## Deploy your first project

[Deploy with Helm](quick-start.md) to start Supabase with managed Postgres and open Studio on your computer. If you already run a dedicated Supabase-compatible database, [check its requirements](guides/external-database.md) before installing the project.

## Connect your application

- [Get your API keys](guides/api-keys.md) and test a request through the gateway.
- [Connect to Postgres](guides/accessing-postgres.md) directly or through the connection pooler.
- [Set up HTTPS](guides/ingress-and-https.md) and [configure Auth](guides/configure-auth.md) for your application.

## Manage your deployment

Use [Configuration](configuration.md) to customize services. See [Architecture](reference/architecture.md) for how the charts and Operator work together, or [Troubleshooting](guides/troubleshooting.md) if a service fails to start.

Supabase Kubernetes is a community-maintained project in early development. Review the [release notes](https://github.com/supabase-community/supabase-kubernetes/releases) before [updating](guides/updating.md).
