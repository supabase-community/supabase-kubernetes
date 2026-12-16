# Upgrading

Upgrade the Operator and its CRDs first. Once the existing projects are ready again, upgrade each project chart to the matching version.

!!! warning "Cluster-wide impact"
    Updating the controller can change the images and settings of every managed project before you run the project upgrade. Schedule a maintenance window across namespaces.

## Prepare

1. Read the [release notes and upstream changelog](../reference/versions.md). Check for breaking changes, database requirements and removed settings.
2. [Back up the deployment](backups.md) and test the upgrade on a restored copy.
3. Compare the target chart defaults with your saved overrides. Review `project.bootstrap` and plan application SQL changes separately.

Set `SUPABASE_VERSION` to the target release number without a leading `v`. Use your complete saved values for each release. Review the defaults with these commands.

```bash
helm show values oci://ghcr.io/supabase-community/charts/supabase-operator \
  --version "$SUPABASE_VERSION"
helm show values oci://ghcr.io/supabase-community/charts/supabase-project \
  --version "$SUPABASE_VERSION"
```

## Upgrade the Operator

Omit `-f operator-values.yaml` if you installed the Operator with chart defaults and have no overrides.

```bash
helm upgrade supabase-operator oci://ghcr.io/supabase-community/charts/supabase-operator \
  -n supabase-operator --version "$SUPABASE_VERSION" \
  -f operator-values.yaml --wait --timeout 5m
kubectl get projects.core.supabase.io -A
```

Check the [component conditions and Jobs](monitoring.md) in each namespace. Investigate any failures before proceeding.

## Upgrade the project

[Apply the project values](../configure/helm.md#apply-changes) with the same target version. Repeat the [installation checks](../quick-start.md#3-verify-installation) and verify sign-in, API access, file downloads and Edge Functions.

!!! danger "Plan database recovery separately"
    A Helm rollback cannot reverse SQL changes or restore files. Follow a documented Postgres upgrade procedure for major version changes. Never start a different major version on an existing data directory without migrating it.
