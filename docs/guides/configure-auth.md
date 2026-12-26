# Configure Auth

Set sign-up options, redirect URLs, and email delivery in `auth.config`. Helm writes this list to `Auth.spec.config`, and the Operator adds the variables to the Auth container.

## Set the redirect URLs

Set `project.publicUrl` to the [public Supabase URL](ingress-and-https.md). The Operator appends `/auth/v1` to derive the Auth endpoint and JWT issuer.

Set `GOTRUE_SITE_URL` to the default URL in your application where users land after sign-in. Use `GOTRUE_URI_ALLOW_LIST` for additional [redirect URLs](https://supabase.com/docs/guides/auth/redirect-urls), separated by commas.

## Configure email sign-up

Create a Secret in the project namespace using files that contain only the SMTP username and password, without trailing newlines.

```bash
kubectl -n supabase-project create secret generic smtp-credentials \
  --from-file=username=./smtp-user \
  --from-file=password=./smtp-password
```

Merge the following settings into `project-values.yaml`. Replace the application URLs, SMTP host, port, and sender details. This example allows new users to sign up and requires email confirmation. Set `GOTRUE_DISABLE_SIGNUP` to `"true"` to close registration.

!!! note "Keep your existing Auth settings"
    Helm replaces the entire `auth.config` list. Include any provider settings you want to keep in the same list.

```yaml title="auth-smtp.yaml"
--8<-- "auth-smtp.yaml"
```

## Add a social sign-in provider (optional)

For Google, add the provider settings to the same `auth.config` list.

1. Register `https://supabase.example.com/auth/v1/callback` with Google, replacing the hostname with your Supabase host.
2. Store the client ID and secret in a Secret in the project namespace. Use `valueFrom.secretKeyRef` for `GOTRUE_EXTERNAL_GOOGLE_CLIENT_ID` and `GOTRUE_EXTERNAL_GOOGLE_SECRET`, as in the SMTP example.
3. Set `GOTRUE_EXTERNAL_GOOGLE_ENABLED` to `"true"` and `GOTRUE_EXTERNAL_GOOGLE_REDIRECT_URI` to the registered callback URL.

See [Social sign-in providers](https://supabase.com/docs/guides/self-hosting/self-hosted-oauth) for other providers and [Auth configuration](https://supabase.com/docs/guides/self-hosting/auth/config) for additional server settings.

## Verify the configuration

[Apply the changes](../configuration.md#apply-changes) and wait for the Auth Deployment to finish rolling out.

```bash
kubectl -n supabase-project rollout status deployment/supabase-project-auth
```

Use your [publishable key to request Auth settings](api-keys.md#verify-the-key). Check the enabled providers under `external` and the value of `disable_signup`. To confirm email delivery, request a password reset for a test account and check that the email links to your Supabase host.
