# Versions and upstream

Install the Operator and both Helm charts at matching versions. Chart versions omit the leading `v` used in the Operator image tag.

<!-- x-release-please-start-version -->
| Artifact | Version |
| --- | --- |
| Operator image | `v0.8.6` |
| `supabase-operator` chart | `0.8.6` |
| `supabase-project` chart | `0.8.6` |
| Supabase self-hosted baseline | [`self-hosted/v0.8.6`][baseline] |

[baseline]: https://github.com/supabase/supabase/releases/tag/self-hosted/v0.8.6

Before [upgrading](../operate/upgrading.md), read the [self-hosted changelog](https://github.com/supabase/supabase/blob/self-hosted/v0.8.6/docker/CHANGELOG.md) and the [Operator release notes](https://github.com/supabase-community/supabase-kubernetes/releases).
<!-- x-release-please-end -->

The Operator adapts the upstream self-hosted deployment to Kubernetes. Some optional Docker Compose features may differ or be unavailable. The Kubernetes API is still in early development.

## Check installed versions

```bash
helm list -n supabase-operator
helm list -n supabase
kubectl -n supabase-operator get deployment supabase-operator-controller-manager \
  -o jsonpath='{.spec.template.spec.containers[?(@.name=="manager")].image}{"\n"}'
```

If the image tag differs from the chart version, check `manager.image.tag` in your saved overrides. For release selection and publication details, see the [maintainer release guide](https://github.com/supabase-community/supabase-kubernetes/blob/main/RELEASES.md).
