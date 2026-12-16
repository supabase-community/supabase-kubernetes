# Data API and Realtime

## Set the API schemas and row limit

The Project shares PostgREST settings with Rest and Studio. This example keeps the default schemas and changes the maximum response size to 500 rows.

```yaml title="values.yaml" hl_lines="4"
project:
  postgrest:
    schemas: public,graphql_public
    maxRows: 500
    extraSearchPath: public
```

`schemas` lists the schemas exposed through the API. `extraSearchPath` lets queries resolve supporting objects. Add a schema only after reviewing permissions on its objects.

[Apply the change](helm.md#apply-changes), check `kubectl -n supabase get rests,studios` and repeat the [REST request](access.md#connect-an-application).

!!! warning "Review grants and row policies"
    Project bootstrap restricts default privileges for new tables and sequences created by `postgres` in `public`. Grant only the operations each role needs and enable RLS with appropriate policies. Review function execution privileges separately. Test using a real application session. See [Securing your data](https://supabase.com/docs/guides/database/secure-data).

## Check Realtime

Realtime is enabled by default. For Postgres Changes, add the intended tables to the `supabase_realtime` publication through your database deployment process. Check membership in the Studio SQL editor.

```sql
select schemaname, tablename
from pg_publication_tables
where pubname = 'supabase_realtime';
```

Subscribe from your app, then change a test row that user can read. If no event arrives, check the publication, row policies, `kubectl -n supabase get realtimes` and WebSocket upgrades through your [Ingress](ingress.md).
