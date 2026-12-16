# Deploy functions

The project chart includes a `hello` function. Edge Runtime executes the code and Studio displays its source. Both mount the same ConfigMap.

## Invoke the sample

With the [gateway tunnel](access.md#open-studio) running, send the publishable key to the function.

```bash
kubectl -n supabase wait --for=condition=Ready edgeruntime/supabase --timeout=5m
PUBLISHABLE_KEY=$(kubectl -n supabase get secret supabase-jwt \
  -o go-template='{{index .data "publishable-key" | base64decode}}')
curl --fail-with-body http://localhost:8000/functions/v1/hello \
  -H "apikey: $PUBLISHABLE_KEY"
```

```json title="Expected response"
{"message":"Hello from Edge Functions!"}
```

!!! warning "Check authorization in your function"
    The chart sets `VERIFY_JWT` to `"false"`. The sample checks the API key. A publishable key alone does not identify a user. Verify user identity and permissions before processing private data.

## Supply your own function

For a small function, use the chart's `hello` entries as a template. In your [project values](helm.md), keep the existing lists intact and add the following pieces.

1. Add your source to a ConfigMap through `extraObjects`, using `index.ts` as the file key.
2. Add a matching volume in both `edgeRuntime.pod.spec.volumes` and `studio.pod.spec.volumes`.
3. Mount the file with `subPath: index.ts` in the two existing containers. A directory mount can introduce symlinks that prevent module loading.

| Container | Example file path |
| --- | --- |
| `edge-runtime` | `/home/deno/functions/greet/index.ts` |
| `studio` | `/app/edge-functions/greet/index.ts` |

[Apply changes](helm.md#apply-changes) and test `/functions/v1/greet` with the credentials your function expects. A `subPath` mount needs a Pod replacement to pick up changes to existing ConfigMap data. Use a new ConfigMap name per revision to trigger a rollout.

For a full directory of functions, use [Git synchronization](functions-git.md).
