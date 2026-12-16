# Design: Helm chart pre-check and shared image build

## Context

Image builds were split between `dev_build.yml` (selective builds for pushes and pull requests) and `push.yml`
(release and manual dispatch, static matrix) with a `matrix.sh` helper. Both are replaced by the shared workflow.
Nothing rendered or validated the Helm chart before this change.

## Decisions

### Run the pre-check inside the shared prechecks workflow

At the pinned toolkit commit, the Helm pre-check (`helm lint`, `helm template`, `kubeconform`) is a job inside
the reusable `prechecks.yml`, not inside `docker-buildx.yml`. Calling `prechecks` from `build.yml` avoids a
separate `helm-precheck.yaml` and keeps one definition of the check across repositories.
`helm-template-extra-args: "--api-versions gateway.networking.k8s.io/v1 --api-versions networking.k8s.io/v1/Ingress --api-versions policy/v1/PodDisruptionBudget"`
is passed to `prechecks`, because that is the workflow that accepts it. It makes the HTTPRoute and Ingress
templates render, and the PodDisruptionBudget render as `policy/v1`. The alternative, a standalone workflow,
would duplicate toolkit logic.

### Three values profiles

`values-minimal.yaml` covers the smallest valid install, `values-max.yaml` enables every optional component the
chart supports, and `values-saas.yaml` covers the SaaS shape. Every profile is rendered and validated, so a
template defect behind a feature flag is caught by at least one of them. Rendering both profiles confirmed the
minimal set of resource kinds is a strict subset of the max set.

### Pin the reusable workflow to a commit SHA

The caller pins `docker-buildx.yml` to a full SHA, so that a change in the toolkit cannot alter this repository's
build unnoticed. The caller grants only `contents: read` and `packages: write`.
`multiplatform_build` also carries `needs: prechecks`. Both shared workflows are pinned to the same toolkit
commit, so that this repository calls one known-good revision.

The build's `concurrency` group and `cancel-in-progress` cover pull requests and pushes to any branch other than
`main`, excluding a branch-deletion event: a new run cancels the previous run for the same ref. A push to `main`,
a release, and a `workflow_dispatch` run keep a unique-per-run group and are never cancelled, because those
builds must run to completion and publish.

### Local execution with `act`

`.actrc` selects `build.yml`, the `multiplatform_build` job, `linux/amd64` and a runner image. The shared workflow
detects `env.ACT`, builds changed components for AMD64, loads images locally and skips registry login
and push. Because `multiplatform_build` needs `prechecks`, `act` runs the `prechecks` jobs first.

## Risks and trade-offs

- The pre-check runs on branch pushes, pull requests and manual dispatches, including those that do not touch
  the chart, so a chart defect can fail an unrelated change. Releases, tag pushes and ref deletions skip it.
- `agent-packages/**` is in `paths-ignore`, so a change to skill files alone does not start the workflow and is
  not validated by it.
- Image selection moves from repository scripts to the toolkit. Component `changeset` entries in
  `.qubership/docker-build-config.cfg` must list every path that influences an image, otherwise it is not
  rebuilt.
- The `kubeconform` schemas are those bundled in the pre-check image. Custom resources without a schema are
  skipped, so they are not validated.

## Migration

No action is needed for deployments. Anything outside this repository that referenced `dev_build.yml` or
`push.yml` by name must be updated to `build.yml`.
