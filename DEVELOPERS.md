# Developer Guide

This guide is for anyone who wants to build, run, test, or contribute to the **Supabase Kubernetes Operator**. For deployment instructions, see the [Quick start](https://supabase-community.github.io/supabase-kubernetes/quick-start/).

## Documentation

Run these commands from the repository root with Python 3.11 or newer.

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install zensical==0.1.6
zensical serve
```

Edit pages in `docs/` and navigation in `zensical.toml`. Include YAML directly
from each chart's `examples/` directory or from `config/samples/` using
`--8<-- "filename.yaml"` inside a YAML code block. Include `chart-version.txt`
where readers need to set the target chart version. Release Please updates it.
Run `zensical build --clean --strict` before submitting changes.

The **Docs** workflow checks pull requests. Each push to `main` updates
`/latest/`, which can include unreleased changes. The root and unversioned
links such as `/quick-start/` redirect to the corresponding page in `latest`.
Use the version selector in the header to read the docs for an installed
release. Each final Operator tag gets one snapshot, shared by both charts.

Keep editing the single `docs/` tree. CI uses the
[Zensical fork of mike](https://zensical.org/docs/compatibility/mkdocs/mike/)
to store the generated versions and `versions.json` on `gh-pages`.
`zensical serve` previews the current checkout. The version selector needs
the published versions index.

Both deployments share a queue and request a GitHub Pages build after pushing.
In **Settings → Pages → Build and deployment**, select **Deploy from a branch**
and choose `gh-pages` with the `/ (root)` folder.

Keep the Helm `index.yaml`, `LICENSE`, `.nojekyll` and any custom domain in
`CNAME` at the root of that branch.

## Following upstream

The Operator aims to follow the behavior of the [Supabase self-hosted Docker setup](https://github.com/supabase/supabase/tree/master/docker), adapting configuration and lifecycle management to Kubernetes. For a fix or behavior change shared with that setup, consider opening a pull request upstream first and link it in the pull request here. Changes specific to Kubernetes belong here. Document intentional differences from upstream and why they are needed.

When adopting an upstream release, review its [self-hosted changelog](https://github.com/supabase/supabase/blob/master/docker/CHANGELOG.md), image versions, configuration, initialization SQL, gateway rules, and function assets. Matching image tags alone does not establish behavioral compatibility. Preserve the relevant upstream change references in pull requests and release notes.

## Prerequisites

- [Go](https://go.dev/dl/) 1.25+ (matching `go.mod`)
- [Docker](https://docs.docker.com/get-docker/) (or another container runtime compatible with the Makefile `CONTAINER_TOOL` variable)
- [kubectl](https://kubernetes.io/docs/tasks/tools/) configured to talk to your cluster
- [make](https://www.gnu.org/software/make/)
- [Kind](https://kind.sigs.k8s.io/) (recommended for local clusters and e2e tests)

## Project Layout

This is a standard [Kubebuilder](https://book.kubebuilder.io/) project:

- `api/v1alpha1/` — CRD Go types and generated DeepCopy code
- `internal/controller/` — reconciliation logic
- `internal/database/`, `internal/project/`, `internal/function/`, etc. — domain-specific reconciler packages
- `config/` — Kubernetes manifests (CRDs, RBAC, manager deployment)
- `test/e2e/` — end-to-end tests

For the full set of conventions, see [`AGENTS.md`](./AGENTS.md).

## Quick Start (Local Development)

The fastest way to get the Operator running locally is with a Kind cluster:

```bash
make kind-up
make generate
make manifests
make install
make run
kubectl apply -k config/samples
```

When you are done, tear down the cluster:

```bash
make kind-down
```

## Common Workflows

### Build the manager binary

```bash
make build
```

### Run the controller locally

This starts the controller against the cluster configured in `~/.kube/config`:

```bash
make run
```

### Run unit tests

```bash
make test
```

### Lint your changes

```bash
make lint
```

To auto-fix issues when possible:

```bash
make lint-fix
```

### Regenerate manifests and code

Run these after editing `*_types.go` or Kubebuilder markers:

```bash
make manifests
make generate
```

### Build and push the Operator image

```bash
make docker-build IMG=example.com/supabase-operator:v0.0.1
make docker-push IMG=example.com/supabase-operator:v0.0.1
```

### Deploy to a cluster

```bash
make deploy IMG=example.com/supabase-operator:v0.0.1
```

To remove the deployed resources:

```bash
make undeploy
```

### Run end-to-end tests

Run `make e2e:run` to prepare an isolated Kind cluster and run the Ginkgo suite with the `e2e` build tag. The suite requires Kind, Docker, Helm, kubectl, Git and curl. The utility tests in `test/utils` run with `make test`.

`make e2e:run` depends on `make e2e:setup`, which creates or reuses the cluster and writes `e2e.kubeconfig` at the repository root. To inspect the cluster, run `kubectl --kubeconfig e2e.kubeconfig get nodes`. Run `make e2e:destroy` to delete the cluster and its kubeconfig.

The suite currently has no `It` blocks. Make prepares the cluster, but Ginkgo reports zero specs and skips its hooks until you add tests.

`BeforeSuite` builds the operator images for the current checkout and the latest stable GitHub release, then loads both into the cluster.

Each scenario in `test/e2e` uses an ordered `Describe` with its own installation in `BeforeAll`.

- `postinstall_test.go` installs the current operator and project with chart defaults, overriding the operator image for Kind and setting `crd.keep=false` for cleanup.
- `upgrade_test.go` installs the stable release, then upgrades the operator and CRDs followed by the existing project using the current charts.

Each `AfterAll` removes the project before the operator, deletes their namespaces and checks that no Supabase CRDs remain. The scenarios run sequentially and can run in either order.

The cluster name defaults to `supabase-test-e2e` and the current image tag defaults to `e2e`. Override them with `KIND_CLUSTER` and `E2E_IMAGE_TAG`. Use the same `KIND_CLUSTER` for setup, testing and cleanup.

## Before Submitting a Pull Request

- Run `make lint-fix` and `make test`
- Run `make manifests` and `make generate` if you changed API types or markers
- Run `make e2e:run` if your change affects reconciliation or deployment behavior
- Keep the project structure and conventions described in [`AGENTS.md`](./AGENTS.md)
