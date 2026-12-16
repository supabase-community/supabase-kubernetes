# Ingress and HTTPS

Expose Studio and all HTTP APIs on one hostname. The Ingress sends requests to Envoy, where Studio authentication and API routing remain in effect.

## Prepare the endpoint

Point `supabase.example.com` at your Ingress controller and identify its class with `kubectl get ingressclass`. Configure HTTPS redirects and WebSocket support on that controller. The project chart expects a controller and certificate to be available.

If your certificate manager already provides the TLS Secret, use its name below. Otherwise create it from your certificate chain and private key.

```bash
kubectl -n supabase create secret tls supabase-tls \
  --cert=fullchain.pem --key=privkey.pem
```

## Route requests

Replace the sample hostname and class throughout. Merge this block and the [application redirect settings](urls.md) into your existing configuration.

```yaml title="values.yaml" hl_lines="2 6 10"
project:
  publicUrl: https://supabase.example.com
ingress:
  enable: true
  className: nginx
  host: supabase.example.com
  tls:
    - secretName: supabase-tls
      hosts:
        - supabase.example.com
```

Use `ingress.annotations` for controller-specific options. Keep `envoy.enable` on and preserve its named Service port `envoy` when customizing the Service.

## Verify the public URL

[Apply the settings](helm.md#apply-changes), then check the assigned address and authentication challenge.

```bash
kubectl -n supabase get ingress
curl -I https://supabase.example.com/
```

Expect a valid certificate and a `401` challenge until you log in to Studio. Repeat the [REST check](access.md) with the new URL and update your clients. Postgres and Supavisor remain private.
