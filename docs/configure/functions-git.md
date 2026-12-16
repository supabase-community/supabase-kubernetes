# Git synchronization and cache

Use a Git repository as the source for a collection of functions. Separately, you can keep Deno dependency downloads across Pod replacements.

## Sync function source

Set the repository, branch, functions path and sync interval below. Point the example at a trusted repository you control before deploying. Each function lives in its own directory with an `index.ts` entry point.

??? example "Project values for Git synchronization"
    ```yaml title="functions-git-sync.yaml"
    --8<-- "functions-git-sync.yaml"
    ```

The sidecars copy files into independent Pod volumes. Changes can reach Studio and Edge Runtime at different times. The copy step can leave deleted files behind until Pods are replaced. Preserve the Operator's `main/` router and `deno.jsonc`.

[Apply changes](helm.md#apply-changes). Inspect `kubectl -n supabase logs deployment/supabase-edge-runtime -c functions-sync`, then check the source in Studio and invoke your function through Envoy.

## Persist Deno downloads

Create a PVC in the project namespace that supports the access pattern of every replica. Set the claim name below. This example keeps the chart's original `hello` function.

```yaml title="functions-cache-pvc.yaml"
--8<-- "functions-cache-pvc.yaml"
```

!!! tip "Using both examples"
    Keep the `functions` volume from the Git example and add the `deno-cache` entry to the same `edgeRuntime.pod.spec.volumes` list. Applying both files in sequence replaces the first volume list.

After applying the values, check that the PVC is bound and the Edge Runtime Pod mounts it at `/root/.cache/deno`.
