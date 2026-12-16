# Workload customization

Use Helm to override selected workload fields while the Operator continues to generate the surrounding Pod and Service configuration.

## Add resources and annotations

This example reserves CPU and memory for Auth and annotates its Service for local tooling. Adjust requests to measured usage.

```yaml title="values.yaml"
auth:
  pod:
    spec:
      containers:
        - name: auth # (1)!
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
  service:
    metadata:
      annotations:
        example.com/team: identity
```

1.  Match the generated container name. A new name describes a different container. Preserve chart-supplied entries when modifying lists.

Use `pod.spec.nodeSelector`, `affinity` and `tolerations` to control placement. Check node labels and volume topology first. Keep required Service ports, especially the named `envoy` port used by [Ingress](ingress.md).

[Apply changes](helm.md#apply-changes) and inspect `kubectl -n supabase describe deployment supabase-auth` and `kubectl -n supabase describe service supabase-auth`.

## Manage additional objects

Both charts accept `extraObjects` as a list or map of templated resource strings. Helm manages their lifecycle with the release. Only use trusted values. Keep credentials in separate Secrets.

!!! warning "Preserve function mounts"
    The project chart creates the default `hello` ConfigMap through `extraObjects`. If you replace this list, preserve the ConfigMap or update the matching mounts in both [Edge Runtime and Studio](functions.md).
