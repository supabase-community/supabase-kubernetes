# Ingress and HTTPS

Expose Studio and the Supabase APIs on one HTTPS hostname. The Ingress controller terminates TLS and forwards requests to the Envoy Service. Keep `envoy.enable` set to `true`.

## Prepare the hostname and certificate

Point the hostname at your Ingress controller. Check that the controller supports WebSocket upgrades for Realtime and forwards the original host and protocol.

Find the Ingress class to use with `kubectl get ingressclass`. If you already have a certificate and private key for the hostname, store them in the project namespace.

```bash
kubectl -n supabase-project create secret tls supabase-tls \
  --cert=fullchain.pem --key=privkey.pem
```

If a certificate manager already provides a TLS Secret in that namespace, use its name in the next step.

## Configure the project

Merge these settings into `project-values.yaml`. Replace `traefik` with your Ingress class and use the same hostname in `project.publicUrl`, `ingress.host`, and `ingress.tls`. Only `project.publicUrl` includes the scheme.

```yaml title="ingress-https.yaml"
--8<-- "ingress-https.yaml"
```

The chart routes the entire `/` prefix to Envoy. Keep the request paths intact. For [Auth redirects](configure-auth.md), set the application URL separately.

## Verify HTTPS

[Apply the changes](../configuration.md#apply-changes), then check the Ingress address and request a protected route without an API key. Replace the example hostname with yours.

```bash
kubectl -n supabase-project get ingress supabase-project
curl -i https://supabase.example.com/auth/v1/settings
```

With Auth enabled, expect `401 Unauthorized` from Envoy. Open the same host at `/` to sign in to Studio with the [dashboard credentials](../reference/secrets.md#database-and-component-credentials).
