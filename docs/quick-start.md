# Deploy with Helm

Install the Supabase Operator and deploy one project with managed Postgres. You'll access Studio at `http://localhost:8000` through the Envoy gateway.

## Before you begin

- Install Helm with OCI support and `kubectl`. Check that you can create namespaces, CRDs, and cluster roles.
- Allow Helm to reach GHCR and the cluster to pull container images and download Edge Runtime dependencies.
- Provide a default StorageClass that supports `ReadWriteOnce`. The default claims request 20 Gi for Postgres, 5 Gi for Storage, and 1 Gi for Studio.

```bash
kubectl config current-context
kubectl get nodes
kubectl get storageclass
```

If you need a [custom cluster domain](configuration.md#configure-the-operator) or [specific storage classes](configuration.md#database-and-persistent-storage), prepare the corresponding values file before installing.

## Install the Operator

Use the same version for both charts. Run the commands in the same shell.

--8<-- "chart-version.txt"

If the cluster already runs the Operator, [check its version](reference/helm.md#versions), set `SUPABASE_VERSION` to match, and skip the install command.

```bash
helm install supabase-operator \
  oci://ghcr.io/supabase-community/charts/supabase-operator \
  --version "$SUPABASE_VERSION" \
  --namespace supabase-operator --create-namespace \
  --wait --timeout 5m
```

Check that the manager is available and the API server has established all 14 CRDs.

```bash
kubectl -n supabase-operator rollout status deployment/supabase-operator-controller-manager
kubectl get crd -o name | grep '\.core\.supabase\.io$' |
  xargs kubectl wait --for=condition=Established --timeout=2m
```

## Deploy a project

The default chart creates a `SingleDatabase`. To [use an external database](guides/external-database.md), prepare it first. If you have a project values file, append `-f project-values.yaml` to the command.

```bash
helm install supabase-project \
  oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION" \
  --namespace supabase-project --create-namespace
```

These guides use `supabase-project` as the release, namespace, and project name. To deploy another project, use a separate namespace and adjust the commands accordingly.

## Verify the deployment

Helm finishes before the Operator has started all services. Wait for the resources in the default installation. For an external database, replace `singledatabase` with `externaldatabase`. Adjust the component list if you changed the defaults.

```bash
kubectl -n supabase-project wait --for=condition=Ready --timeout=20m \
  singledatabase/supabase-project project.core.supabase.io/supabase-project \
  auth/supabase-project edgeruntime/supabase-project envoy/supabase-project \
  meta/supabase-project realtime/supabase-project rest/supabase-project \
  storage.core.supabase.io/supabase-project studio/supabase-project \
  supavisor/supabase-project

kubectl -n supabase-project get pods,pvc,jobs
```

Look for ready service Pods and bound claims. Completed setup Jobs disappear automatically. If a resource stays pending, [check its status and events](guides/troubleshooting.md).

## Access Supabase Studio

Read the dashboard credentials in a private terminal. This command prints the username and password on separate lines.

```bash
kubectl -n supabase-project get secret supabase-project-envoy-auth \
  -o go-template='{{ .data.username | base64decode }}{{ "\n" }}{{ .data.password | base64decode }}{{ "\n" }}'
```

Start a local port-forward and leave it running.

```bash
kubectl -n supabase-project port-forward service/supabase-project-envoy 8000:8000
```

Open [Studio](http://localhost:8000) and sign in with the dashboard credentials. In another terminal, [verify your API key](guides/api-keys.md) or [connect to Postgres](guides/accessing-postgres.md). For public access, [configure Ingress and HTTPS](guides/ingress-and-https.md).

## Uninstall Supabase

!!! danger "Back up your data first"
    Removing the project can delete its PVCs and generated Secrets. Check your volume reclaim policy and verify that you can restore the database, files, and credentials.

Remove the project while the Operator is running so it can finish cleanup.

```bash
helm uninstall supabase-project -n supabase-project --wait
kubectl get projects.core.supabase.io -A
```

Only remove the shared Operator when no projects or other Supabase resources still need it. The chart keeps CRDs by default.

```bash
helm uninstall supabase-operator -n supabase-operator --wait
```
