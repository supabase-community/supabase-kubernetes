# Public URL and redirects

An Auth flow uses three different addresses. For an application at `app.example.com` with the [gateway](ingress.md) on `supabase.example.com`, use these values.

| Setting | Example | Used by |
| --- | --- | --- |
| `project.publicUrl` | `https://supabase.example.com` | Clients and services reaching the gateway |
| `GOTRUE_SITE_URL` | `https://app.example.com` | Default return destination after sign-in |
| Provider callback | `https://supabase.example.com/auth/v1/callback` | OAuth provider returning control to Auth |

## Choose allowed destinations

Edit these entries in the existing `auth.config` list. Keep the remaining list entries. For multiple permitted destinations use a comma-separated list of application redirects.

```yaml title="Entries in auth.config"
- name: GOTRUE_SITE_URL
  value: "https://app.example.com"
- name: GOTRUE_URI_ALLOW_LIST
  value: "https://app.example.com/welcome,https://app.example.com/reset"
```

Use [explicit redirect paths](https://supabase.com/docs/guides/auth/redirect-urls) for production. Match the scheme, host, port and path passed by your application. The default site URL is `http://localhost:3000`.

[Apply changes](helm.md#apply-changes) and exercise a sign-in and password recovery. Verify that each arrives at the expected application page. If links still open localhost, check the URL in the Auth configuration and request a fresh link.
