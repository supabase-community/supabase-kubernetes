# Social login

Use Google as a first OAuth provider. You need a [public gateway](ingress.md) and a web application that initiates sign-in.

## Register the callback

Create a web client using the [Google sign-in guide](https://supabase.com/docs/guides/auth/social-sign-in/auth-google). Register this redirect URI, substituting your own Supabase hostname.

```text
https://supabase.example.com/auth/v1/callback
```

Add your application's return destination to [Auth redirects](urls.md). Store the client ID and secret in separate files without trailing newlines.

```bash
kubectl -n supabase create secret generic google-oauth-credentials \
  --from-file=client-id=./google-client-id \
  --from-file=client-secret=./google-client-secret
```

## Enable the provider

Append these entries to `auth.config` in your project values. Keep your site URL, allowed redirects and other sign-in methods.

```yaml title="Entries in auth.config"
- name: GOTRUE_EXTERNAL_GOOGLE_ENABLED
  value: "true"
- name: GOTRUE_EXTERNAL_GOOGLE_CLIENT_ID
  valueFrom:
    secretKeyRef:
      name: google-oauth-credentials
      key: client-id
- name: GOTRUE_EXTERNAL_GOOGLE_SECRET
  valueFrom:
    secretKeyRef:
      name: google-oauth-credentials
      key: client-secret
- name: GOTRUE_EXTERNAL_GOOGLE_REDIRECT_URI
  value: "https://supabase.example.com/auth/v1/callback"
```

[Apply the configuration](helm.md#apply-changes). Sign in from your app in a private browser window. Check that Google returns to Auth and that Auth redirects to your application with a session.

For GitHub or Azure, start from the provider examples in the [project chart](../reference/project.md). Each provider needs its own client registration and Secret.
