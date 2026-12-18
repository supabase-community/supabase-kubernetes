# API Keys

The Operator generates API keys in the `supabase-project-jwt` Secret for the [Helm deployment](../quick-start.md). Use the publishable key in client applications. Reserve the secret key for trusted backend services that need elevated access.

!!! warning "Protect the project Secret"
    The same Kubernetes Secret holds both API keys and JWT signing material. Anyone with permission to read it can access all of its contents. Never distribute the entire Secret to clients.

## Get the publishable key

Read the `publishable-key` field into a shell variable. Keep the terminal open to use this variable in other guides.

```bash
SUPABASE_PUBLISHABLE_KEY=$(kubectl -n supabase-project get secret supabase-project-jwt \
  -o go-template='{{ index .data "publishable-key" | base64decode }}')
```

## Verify the key

Start the [Envoy port-forward](../quick-start.md#access-supabase-studio) in another terminal. With Auth enabled, request the project's public Auth settings through the gateway.

```bash
curl -i -H "apikey: $SUPABASE_PUBLISHABLE_KEY" http://localhost:8000/auth/v1/settings
```

Expect HTTP `200` and a JSON response. A `401` means the gateway rejected the key. Check that you read the Secret for the project you forwarded.

## Use a key in a backend

For a workload in the project namespace, use `valueFrom.secretKeyRef` to inject only the field it needs from `supabase-project-jwt`. Choose `publishable-key` for ordinary user requests or `secret-key` for privileged operations.

For a trusted server outside the cluster, retrieve the secret key in a private shell and store it in your server's secret manager.

```bash
SUPABASE_SECRET_KEY=$(kubectl -n supabase-project get secret supabase-project-jwt \
  -o go-template='{{ index .data "secret-key" | base64decode }}')
```

The secret key bypasses RLS. Keep it out of browser bundles, logs, and Helm values. Run `unset SUPABASE_SECRET_KEY` when you're done.

To replace the generated keys, follow [Rotate Credentials](rotate-credentials.md#rotate-api-keys-and-jwt-signing-keys). The publishable key, secret key, and JWT signing keys change together.

See [Secrets](../reference/secrets.md) for the legacy fields and [Supabase API keys](https://supabase.com/docs/guides/getting-started/api-keys) for the permissions each key grants.
