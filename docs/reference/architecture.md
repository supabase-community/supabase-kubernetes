# Architecture

[Install the Operator](../quick-start.md) once per cluster. Each project has its own Helm release. The Operator watches the [custom resources](custom-resources.md) in each project namespace and keeps the corresponding Kubernetes resources in sync.

## What each release manages

| [Helm chart](helm.md) | What it installs |
| --- | --- |
| `supabase-operator` | The controller manager, cluster-wide CRDs and permissions, and the manager's metrics Service by default. |
| `supabase-project` | A database resource, a `Project`, and a resource for each enabled component. The chart also manages the optional Ingress and any `extraObjects`, including the default `hello` function ConfigMap. |

The project chart creates the component resources alongside the `Project`. Each component references its project by name. Creating a `Project` alone sets up the shared infrastructure without enabling any components. To change a workload, update the [project configuration](../configuration.md). The Operator can overwrite direct edits to the workload.

## How reconciliation works

<figure markdown="block">

```mermaid
flowchart TD
    DB["SingleDatabase or ExternalDatabase"] -->|Connection details| P["Project"]
    P -->|Shared configuration and Secrets| C["Component controllers"]
    C --> W["Deployments, StatefulSets and DaemonSets"]
    C --> S["Services, ConfigMaps, Secrets and PVCs"]
```

</figure>

1. **Resolve the database.** `SingleDatabase` provisions Postgres with a StatefulSet, a PVC, a Service, and a password Secret. `ExternalDatabase` resolves the connection details and an existing password Secret.
2. **Prepare the project.** The Project controller runs the initial database bootstrap by default, generates the shared [Secrets](secrets.md), and runs Jobs to synchronize JWT expiration and database role passwords.
3. **Reconcile the components.** Each controller builds its workload from the component spec and project settings. It reports readiness independently. Check the individual components even after `Project` reports `Ready=True`.

## How traffic flows

HTTP clients reach Envoy through the optional Ingress or a port-forward. Envoy discovers the components for the project and routes requests to Studio and the APIs through their [Services](services.md). Studio uses Meta to manage Postgres and can query Analytics for logs collected by Vector.

Database clients connect directly to Postgres or through Supavisor. Both paths use the Postgres protocol and bypass the HTTP gateway.

## Who owns the data

The Operator sets owner references on the PVCs for `SingleDatabase`, `Storage`, and `Studio`. Removing the owning resource can delete the claim. The volume's reclaim policy determines what happens to the underlying data.

Back up data and credentials before disabling a stateful component, switching database resources, or uninstalling the project. An external database has its own lifecycle, but the Project controller still writes to it during initialization and synchronization.
