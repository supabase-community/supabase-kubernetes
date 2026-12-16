# Access your project

Once the [installation](../quick-start.md) is ready, open Studio and try the REST API from your machine. All commands assume the project namespace and name are `supabase`.

## Open Studio

Forward the Envoy gateway and leave the terminal running.

```bash
kubectl -n supabase port-forward svc/supabase-envoy 8000:8000
```

In another terminal, retrieve the Studio login. Run this in a private terminal where output is not recorded.

```bash
kubectl -n supabase get secret supabase-envoy-auth \
  -o go-template='{{.data.username | base64decode}}{{"\n"}}{{.data.password | base64decode}}{{"\n"}}'
```

Open [localhost:8000](http://localhost:8000) and enter the username and password shown on the two lines. Envoy protects Studio with HTTP Basic authentication. Your application users sign in separately through Auth.

## Connect an application

=== "Client application"

    Retrieve the publishable key. Pass it to your Supabase client together with `http://localhost:8000` while developing locally.

    ```bash
    kubectl -n supabase get secret supabase-jwt \
      -o go-template='{{index .data "publishable-key" | base64decode}}{{"\n"}}'
    ```

    Check [Data API privileges and RLS](data-api.md) before allowing users to query tables.

=== "Server-side API check"

    Use the server key to request the OpenAPI description from PostgREST. Expect a JSON document describing the available endpoints.

    ```bash
    kubectl -n supabase wait --for=condition=Ready rest/supabase --timeout=5m
    SUPABASE_SECRET_KEY=$(kubectl -n supabase get secret supabase-jwt \
      -o go-template='{{index .data "secret-key" | base64decode}}')
    curl --fail-with-body http://localhost:8000/rest/v1/ \
      -H "apikey: $SUPABASE_SECRET_KEY"
    unset SUPABASE_SECRET_KEY
    ```

!!! danger "Keep server credentials private"
    [Secret API keys](https://supabase.com/docs/guides/getting-started/api-keys) provide privileged access that bypasses RLS. Keep them out of client applications, Git, screenshots and logs. See [Secrets and credentials](../reference/secrets.md).

Closing the tunnel ends local access. To connect other machines, [configure HTTPS](ingress.md). For SQL clients, choose [direct Postgres](postgres.md) or [connection pooling](supavisor.md).

[Next · Configure with Helm :lucide-arrow-right:](helm.md){ .md-button }
