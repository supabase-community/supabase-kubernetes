# Rotate Credentials

Rotate one set of credentials at a time. The Operator recreates the selected Secret and rolls out new Pods for the components that use it. Update your applications and external integrations separately.

## Before you begin

These commands use the release and namespace from [Deploy with Helm](../quick-start.md). Adjust the names if you customized the release. Check the cluster context, the Operator rollout, and the owner of the Secret you plan to replace.

```bash
kubectl config current-context
kubectl -n supabase-operator rollout status deployment/supabase-operator-controller-manager
kubectl -n supabase-project get secret supabase-project-envoy-auth \
  supabase-project-jwt supabase-project-postgres-auth --ignore-not-found \
  -o custom-columns='SECRET:.metadata.name,OWNER:.metadata.ownerReferences[0].kind,NAME:.metadata.ownerReferences[0].name'
```

Plan a maintenance window. Keep the Operator running and pause affected traffic until you [verify the rotation](#verify-the-rotation).

!!! danger "Choose only one procedure"
    Proceed only if the Secret belongs to the expected [Supabase resource](../reference/secrets.md#credential-lifecycle). Never delete `supabase-project-keys` to rotate credentials. Existing data may depend on its encryption keys.

## Rotate Studio credentials

Recreating the Envoy Secret resets the Studio HTTP Basic username to `supabase` and generates a new password. Your application's Auth users are unaffected.

```bash
kubectl -n supabase-project delete secret supabase-project-envoy-auth
kubectl -n supabase-project wait --for=create secret/supabase-project-envoy-auth --timeout=2m
```

## Rotate API keys and JWT signing keys

Recreating the JWT Secret replaces the publishable, secret, and legacy API keys together with the signing keys. Once services load the new keys, they reject the previous API keys and access tokens signed with the old keys. Avoid deleting individual fields, which can leave the Secret with mismatched keys and tokens.

```bash
kubectl -n supabase-project delete secret supabase-project-jwt
kubectl -n supabase-project wait --for=create secret/supabase-project-jwt --timeout=2m
```

## Rotate the Postgres password

Use this procedure only for `SingleDatabase`. The Operator cannot recreate the password Secret you provide for an [external database](external-database.md).

!!! warning "Postgres restarts and resets the Supavisor schema"
    Active connections drop when Postgres restarts. The `supabase-project-sync-password` Job changes the passwords of built-in roles. It also drops and recreates the `_supavisor` schema in the `_supabase` database. Preserve any custom Supavisor configuration before continuing.

Check for previous `supabase-project-sync-jwt` and `supabase-project-sync-password` Jobs. Wait for them to finish and disappear before rotating the password.

```bash
kubectl -n supabase-project get jobs
```

Recreate the password Secret.

```bash
kubectl -n supabase-project delete secret supabase-project-postgres-auth
kubectl -n supabase-project wait --for=create secret/supabase-project-postgres-auth --timeout=2m
```

## Verify the rotation

The replacement Secret can appear before the new Pods start. Check that the affected Pods have been replaced and are ready. For Postgres, also wait for the Project to finish synchronizing passwords. Completed Jobs disappear automatically.

```bash
kubectl -n supabase-project get pods,jobs
kubectl -n supabase-project get projects.core.supabase.io,envoys,singledatabases
kubectl -n supabase-project rollout status deployment,statefulset --timeout=5m
```

If the Secret is missing or a rollout stalls, [inspect the resource conditions and Job logs](troubleshooting.md). Once the affected resources report `Ready=True`, restart any interrupted port-forwards and check the credential you changed.

| Credential | How to verify |
| --- | --- |
| Studio | [Read the new dashboard credentials](../quick-start.md#access-supabase-studio) and sign in from a private browser window. |
| API keys and JWT | [Retrieve and verify the new API key](api-keys.md). Update client and server keys, then sign in again to get a fresh access token. |
| Postgres | Update connection strings and [open a new Supavisor session](accessing-postgres.md#connect-with-psql) with the new password. Restart application connection pools that still use the old password. |
