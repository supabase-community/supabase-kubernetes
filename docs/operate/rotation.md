# Credential rotation

Rotate one credential at a time during a maintenance window. Start with a [verified backup](backups.md), identify every consumer and arrange how replacement values will reach them.

## Choose the credential

| Managed Secret | Impact |
| --- | --- |
| `supabase-envoy-auth` | Studio's HTTP Basic login changes. The generated username is `supabase`. |
| `supabase-postgres-auth` | The managed database password changes. Allow time for Pod replacement and role synchronization. Update database and Supavisor clients. |
| `supabase-jwt` | Signing keys and API keys change together. Clients using old keys and sessions signed with previous keys can fail as services reload. |

!!! danger "Protect encryption keys"
    Keep `supabase-keys` and other encryption material intact. Replacing them can make encrypted data unreadable. Manage external database and provider credentials through their respective owners.

## Example · Rotate Studio access

Check the current context and the owner of the generated Secret. Verify that the Operator and Envoy are healthy.

```bash
kubectl config current-context
kubectl -n supabase get envoy supabase
kubectl -n supabase get secret supabase-envoy-auth \
  -o jsonpath='{.metadata.ownerReferences[*].kind}{"\n"}'
```

When ready to invalidate the current login, delete the Operator-managed Envoy Secret. The controller generates fresh credentials.

```bash
kubectl -n supabase delete secret supabase-envoy-auth
```

Wait for the new Secret and a fresh Envoy rollout. Compare creation times and check the component status.

```bash
kubectl -n supabase get secret supabase-envoy-auth
kubectl -n supabase get pods,envoys
kubectl -n supabase rollout status deployment/supabase-envoy
```

Retrieve the [new Studio login](../configure/access.md#open-studio) and test in a private browser window. Verify the previous login no longer works.

For the other two managed Secrets, use the same recreation process only after preparing all affected clients. Inspect Project sync Jobs, distribute new values securely and repeat the [API](../configure/access.md) or [pooler](../configure/supavisor.md) checks before resuming traffic.
