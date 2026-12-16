# Production checklist

Use this checklist to review a deployment with the people who own the cluster and the application. The default project runs a single Postgres instance. Decide how long your application can be offline and how much data you can afford to lose before choosing that topology.

## Access and identity

- [ ] Verify [HTTPS](../configure/ingress.md), certificate renewal and the Studio login challenge.
- [ ] Test [sign-in redirects](../configure/urls.md), email confirmation and password recovery from the actual app.
- [ ] Verify access with an anonymous client and two independent users. Check that [database policies](../configure/data-api.md) keep their data separate.
- [ ] Restrict access to [Secrets](../reference/secrets.md), Pod logs and port forwarding. Keep database ports private.
- [ ] Review authentication and authorization for every [Edge Function](../configure/functions.md).

## Capacity and availability

- [ ] Test expected load with realistic [resource requests](scaling.md) and a [connection budget](../configure/supavisor.md).
- [ ] Check disk growth, volume expansion support and reclaim policies for [each claim](../configure/volumes.md).
- [ ] Alert on service failures, pending Jobs, low disk space and recurring Pod restarts. Test [monitoring](monitoring.md) from outside the cluster.
- [ ] Set a retention policy and review personal data before enabling [log collection](../configure/analytics.md).

## Recovery

- [ ] Restore a [backup](backups.md) in isolation and measure time to recover.
- [ ] Record chart versions, project values, function revisions and where encryption keys are backed up.
- [ ] Test [upgrades](upgrading.md) and [credential rotation](rotation.md) with a disposable project first.
