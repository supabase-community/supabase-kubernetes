# Email and SMTP

Email sign-in is enabled by default. Users must confirm their address, so configure a mail provider before opening registration.

## Store SMTP credentials

Prepare two protected files containing the username and password with no trailing newlines. Create the Secret in your project namespace.

```bash
kubectl -n supabase create secret generic smtp-credentials \
  --from-file=username=./smtp-username --from-file=password=./smtp-password
```

## Configure Auth

Set your [application URLs](urls.md) first. Append these entries to the existing `auth.config` list. Use the sender, host and port assigned by your provider.

```yaml title="Entries in auth.config"
- name: GOTRUE_SMTP_ADMIN_EMAIL
  value: "accounts@example.com"
- name: GOTRUE_SMTP_SENDER_NAME
  value: "Example"
- name: GOTRUE_SMTP_HOST
  value: "smtp.example.com"
- name: GOTRUE_SMTP_PORT
  value: "587"
- name: GOTRUE_SMTP_USER
  valueFrom:
    secretKeyRef:
      name: smtp-credentials
      key: username
- name: GOTRUE_SMTP_PASS
  valueFrom:
    secretKeyRef:
      name: smtp-credentials
      key: password
- name: GOTRUE_MAILER_URLPATHS_INVITE
  value: "/auth/v1/verify"
- name: GOTRUE_MAILER_URLPATHS_CONFIRMATION
  value: "/auth/v1/verify"
- name: GOTRUE_MAILER_URLPATHS_RECOVERY
  value: "/auth/v1/verify"
- name: GOTRUE_MAILER_URLPATHS_EMAIL_CHANGE
  value: "/auth/v1/verify"
```

Keep `GOTRUE_EXTERNAL_EMAIL_ENABLED` set to `"true"` and `GOTRUE_MAILER_AUTOCONFIRM` set to `"false"` for confirmation emails. [Apply changes](helm.md#apply-changes) and register a test user.

??? question "No confirmation email?"
    Check the sender verification and [SMTP provider settings](https://supabase.com/docs/guides/auth/auth-smtp), then inspect `kubectl -n supabase logs deployment/supabase-auth --tail=50`. Confirm that the cluster can reach your SMTP host and that the email link reaches your gateway over HTTPS.
