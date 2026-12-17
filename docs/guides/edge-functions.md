# Run Edge Functions

The project chart enables Edge Runtime and mounts a `hello` function from a ConfigMap into both Edge Runtime and Studio. You can invoke it before adding your own functions.

## Invoke the default function

With the [Envoy port-forward](../quick-start.md#access-supabase-studio) running, use your [publishable key](api-keys.md) to call `hello`. If you configured [Ingress](ingress-and-https.md), replace `http://localhost:8000` with your public URL.

```bash
curl -fsS http://localhost:8000/functions/v1/hello \
  -H "apikey: $SUPABASE_PUBLISHABLE_KEY"
```

Expect a JSON response with the message `Hello from Edge Functions!`.

!!! note "Function authentication"
    The chart sets `VERIFY_JWT` to `"false"` by default. The `hello` function checks the API key itself. Choose the [authentication checks](https://supabase.com/docs/guides/functions/auth) your own functions need.

## Sync functions from Git

Merge the example into `project-values.yaml`. Set `GIT_REPOSITORY` and `GIT_BRANCH` to a trusted repository and branch that the Pods can read. Set `FUNCTIONS_PATH` to the directory containing your functions. Each function needs an entry point such as `hello/index.ts`.

The example replaces the default function mounts. A sidecar in each Edge Runtime and Studio Pod copies the files into a local `emptyDir` every five minutes. The Operator supplies the router under `main/` and the shared `deno.jsonc`.

??? example "Git sync values"
    ```yaml title="functions-git-sync.yaml"
    --8<-- "functions-git-sync.yaml"
    ```

## Check the rollout

[Apply the changes](../configuration.md#apply-changes), then check that the sync container can fetch the repository.

```bash
kubectl -n supabase-project rollout status deployment/supabase-project-edge-runtime
kubectl -n supabase-project logs deployment/supabase-project-edge-runtime -c functions-sync
```

Repeat the `hello` request with your function name and its required credentials. If the function fails to start, check the `edge-runtime` container logs in the same Deployment.

## Persist the Deno cache (optional)

To keep downloaded dependencies across Pod replacements, create a PVC in the project namespace that supports your replica count and rolling updates. Merge this example into `project-values.yaml`, set `claimName`, and [apply the changes](../configuration.md#apply-changes).

!!! warning "Combine volume lists"
    The cache example uses the default `hello` mount. If you use Git sync, add only the `deno-cache` volume to `edgeRuntime.pod.spec.volumes` alongside the existing `functions` volume. Helm replaces lists when merging values files.

```yaml title="functions-cache-pvc.yaml"
--8<-- "functions-cache-pvc.yaml"
```
