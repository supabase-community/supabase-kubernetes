# Quick start

Install one Supabase project with the default services and a managed Postgres instance.

## Before you begin

- Use a Kubernetes cluster (1.28+ recommended) with a default StorageClass that supports `ReadWriteOnce`. The three default claims request 26 GiB in total.
- Install Helm 3.8+ and `kubectl`. Your account needs permission to create namespaces, CRDs and cluster roles.
- Check that Helm can reach GHCR and your cluster can pull images and download Edge Runtime dependencies.

```bash
kubectl config current-context
kubectl get nodes
kubectl get storageclass
```

If your cluster has no default StorageClass, review [persistent volumes](configure/volumes.md) before installing the project.

## 1. Install the Operator

Use matching versions of both charts. Run the installation commands in the same shell. If your cluster already has an Operator, check its [version](reference/versions.md), set the variable to match it and skip to step 2.

<!-- x-release-please-start-version -->
```bash
export SUPABASE_VERSION=0.8.6
```
<!-- x-release-please-end -->

```bash
helm install supabase-operator oci://ghcr.io/supabase-community/charts/supabase-operator \
  --version "$SUPABASE_VERSION" \
  --namespace supabase-operator --create-namespace \
  --wait --timeout 5m
```

## 2. Install the project

```bash
helm install supabase oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION" \
  --namespace supabase --create-namespace \
  --set fullnameOverride=supabase
```

The examples use `supabase` for the release, namespace and resource name.

## 3. Verify installation

Helm can finish before the Operator has started the services. Wait for the database, project, gateway and Studio.

```bash
kubectl -n supabase wait --for=condition=Ready \
  singledatabase/supabase project/supabase envoy/supabase studio/supabase \
  --timeout=20m
kubectl -n supabase get pods,pvc,jobs
```

Look for bound claims, ready service Pods and completed setup Jobs. If a resource times out, [check its status](operate/troubleshooting.md).

[Next · Access your project :lucide-arrow-right:](configure/access.md){ .md-button .md-button--primary }
