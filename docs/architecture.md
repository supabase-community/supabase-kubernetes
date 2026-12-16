# How it works

A cluster runs one Operator and can host several Supabase projects. Give each project a namespace so its Services, Secrets and persistent storage are easy to identify.

## From Helm to running services

The **operator chart** installs the controller, CRDs and permissions. The **project chart** creates a Project, a database reference and a resource for each enabled component. The controller watches those resources and reconciles the workloads they describe.

```mermaid
flowchart TB
  accTitle: How the two Helm releases work together
  accDescr: The operator chart installs the controller and CRDs. The project chart declares resources that the controller reconciles into workloads. Clients connect through Envoy.
  O["supabase-operator"] --> C["Controller + CRDs"]
  H["supabase-project"] --> R["Project, database and components"]
  C -->|watches| R
  C -->|reconciles| D["Postgres or external connection"]
  C -->|reconciles| S["Studio and API services"]
  C -->|configures| E["Envoy"]
  A["Client"] --> E --> S --> D
```

## What happens at startup

1. **Database** — SingleDatabase starts Postgres with a PVC. Alternatively, ExternalDatabase resolves connection settings and a password reference.
2. **Project** — The Operator runs the database bootstrap when needed, generates project keys and synchronizes JWT settings and role passwords through Jobs.
3. **Components** — Controllers use project settings to configure Deployments, StatefulSets, Services and Secrets. Each component reports its own `Ready` condition.
4. **Access** — Envoy routes HTTP and WebSocket traffic. Database clients connect separately through Postgres or Supavisor.

!!! tip "Where to make changes"
    Change [Helm values](configure/helm.md) to update your deployment. A controller can revert manual edits to the workloads it manages.

You operate the cluster, networking, access controls and backups. Review the [production checklist](operate/production.md) before storing real data.

[Install the two charts :lucide-arrow-right:](quick-start.md){ .md-button }
