# Contributing

[Search existing issues](https://github.com/supabase-community/supabase-kubernetes/issues) before starting. For substantial changes, open an issue to agree on the problem and scope, then fork the repository and submit a pull request.

## Improve a guide

Use the edit icon on a page or edit its Markdown source in `docs/`. Include the task, prerequisites, example and a way to check the result. Reuse chart examples where possible so the site stays in sync with Helm.

Preview from the repository root using the [developer guide](https://github.com/supabase-community/supabase-kubernetes/blob/main/DEVELOPERS.md#documentation). Check both color schemes, copy the example into a clean terminal and verify it against a disposable project.

## Change the Operator

For behavior shared with the [upstream self-hosted setup](https://github.com/supabase/supabase/tree/master/docker), consider contributing upstream first and linking the change here. For Kubernetes-specific behavior, explain how the new behavior affects existing projects.

Use the [developer guide](https://github.com/supabase-community/supabase-kubernetes/blob/main/DEVELOPERS.md) for builds, tests and local setup. Run end-to-end tests only in a dedicated Kind cluster. Update relevant guides and examples in the same pull request.
