---
hide:
  - toc
---

# Supabase on Kubernetes

![Supabase and Kubernetes](assets/light-banner.png#only-light){ .project-banner loading=lazy }
![Supabase and Kubernetes](assets/dark-banner.png#only-dark){ .project-banner loading=lazy }

Run Supabase in your own Kubernetes cluster. Install the Operator once, then use Helm to create a project for each environment. The Operator manages Postgres, credentials and services as your configuration changes.

[How the Operator works :lucide-arrow-right:](architecture.md)

## Start here

<div class="home-cards" markdown>

-   [:lucide-rocket: Install Supabase](quick-start.md)
    Deploy the Operator and your first project with Helm.
-   [:lucide-settings-2: Configure your project](configure/access.md)
    Open Studio, connect an application and set up HTTPS.
-   [:lucide-activity: Prepare for production](operate/production.md)
    Check capacity, monitoring and backups before going live.

</div>

## Explore by service

<div class="home-cards" markdown>

-   [:lucide-database: Database](configure/postgres.md)
    Check that Postgres is ready and connect with psql.
-   [:lucide-lock-keyhole: Authentication](configure/email.md)
    Set up email delivery for sign-up confirmations.
-   [:lucide-folder: Storage](configure/volumes.md)
    Choose a storage class and set volume sizes.
-   [:lucide-zap: Edge Functions](configure/functions.md)
    Test the sample function and deploy your own.
-   [:lucide-radio: Realtime](configure/data-api.md#check-realtime)
    Subscribe to changes in your Postgres tables.
-   [:lucide-chart-column: Analytics](configure/analytics.md)
    Collect project logs and search them in Studio.

</div>

!!! info "Community support"
    This project is in early development and its API may change. [Get help from the community](community/help.md).
