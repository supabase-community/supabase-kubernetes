---
name: Bug report
about: Report a problem with the operator, its Helm charts, or Kubernetes integration.
labels: bug
---

## What happened?

What were you trying to do, and what went wrong? Include the exact error message
or the resource and condition where you saw the problem.

## What did you expect to happen?

Describe the result you expected from the same operation.

## Steps to reproduce

List the shortest sequence that triggers the bug. Include the commands you ran
or the custom resource you applied. If it began after an upgrade, include the
versions you upgraded from and to.

If you used Helm, share a minimal `values.yaml` that reproduces the bug, if
possible. Include only the overrides needed and replace credentials with placeholders.

```yaml
# Paste your minimal values.yaml here.
```

## Environment

Fill in the versions that apply to your setup.

- Kubernetes server version:
- Operator image tag:
- `supabase-operator` chart version:
- `supabase-project` chart version:
- Helm CLI version (for install, render, or upgrade issues):

## Additional diagnostics (optional)

Share relevant Kubernetes events, operator log lines, or the `reason` and
`message` from the affected resource's `status.conditions`. Remove credentials
and Secret data before posting.

If you reproduced this in Supabase self-hosted, link the upstream issue.
