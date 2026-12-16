## Why

Helm chart changes are not validated at pull-request level. Nothing lints the chart, renders it with realistic
values, or validates the rendered manifests against Kubernetes schemas. Rendering defects therefore reach review or
deployment unnoticed.

Image builds were also defined by two repository-local workflows (`dev_build.yml` and `push.yml`) and a matrix
script. The same logic is maintained in several Qubership repositories. It can be replaced by the shared
`platform-ci-toolkit` reusable workflow, which also runs the Helm pre-check.

## What Changes

- Add values profiles `values-minimal.yaml`, `values-max.yaml` and `values-saas.yaml` under
  `operator/charts/helm/opensearch-service/value-profiles/`. `values-minimal.yaml` renders the minimum set of
  chart resources, with optional components disabled. `values-max.yaml` renders the maximum set, with every
  optional component enabled. `values-saas.yaml` renders the SaaS shape.
- Run a Helm pre-check on branch pushes, pull requests and manual dispatches: `helm lint`, `helm template` for every profile, and `kubeconform`
  validation of the rendered manifests. It runs as the `helm-precheck` job inside the reusable `prechecks` workflow, called from
  `build.yml` with `helm-template-extra-args: "--api-versions gateway.networking.k8s.io/v1 --api-versions networking.k8s.io/v1/Ingress --api-versions policy/v1/PodDisruptionBudget"`
  so that the HTTPRoute, Ingress and `policy/v1` PodDisruptionBudget templates render.
- Replace `dev_build.yml`, `push.yml` and `.github/scripts/matrix.sh` with a single `build.yml` that calls
  `Netcracker/platform-ci-toolkit/.github/workflows/docker-buildx.yml`, pinned to a full commit SHA. Component
  selection comes from `.qubership/docker-build-config.cfg`.
- Add a root `.actrc` so `act` runs the image build locally (AMD64 images, nothing published). This follows the
  `adapt-docker-workflow-for-act` skill, which adapts a repository's production Docker image workflow to run
  locally with `nektos/act` while preserving hosted CI and publishing behaviour.
- Update `run_tests.yaml` to wait for `build.yml` instead of `dev_build.yml`.
- Gate `multiplatform_build` on that `prechecks` job (`needs: prechecks`), pinned to the same commit SHA as
  `docker-buildx.yml`, also passing `skill-paths: agent-packages/troubleshoot-opensearch/.apm/skills` so the
  repository's skill files are validated. The image build does not start until `prechecks` succeeds.
- Extend the build's `concurrency` group so a push to any branch other than `main` cancels its own previous
  in-progress build, the same way a pull request already does. Pushes to `main`, releases and manual dispatches
  keep their own unique group and are never cancelled by another run.
- Add Helm lint and render instructions to `AGENTS.md`.

No duplicate-key defect was found in this chart's rendered output, so no template is changed by this proposal.

**BREAKING:** No.

- The chart's API, CRDs, default values, values schema and deployment parameters are unchanged.
- No chart template changes; rendered manifests are unaffected.
- Image names, tags, Dockerfiles, contexts and platforms are preserved.
- Behaviour that changes in CI: the pre-check now runs for branch pushes, pull requests and manual dispatches,
  `dev_build.yml` is no longer a workflow that other automation can reference, the build now waits on a
  `prechecks` job before any image builds, and pushing again to the same non-main branch cancels the previous
  build for that branch. `run_tests.yaml` was the only in-repository reference to `dev_build.yml` and is
  updated.

## Capabilities

### New Capabilities

- `helm-chart-validation`: lint, multi-profile rendering and manifest schema validation of the Helm chart.
- `ci-image-build`: image build and publish workflow based on the shared reusable workflow, gated on a shared
  `prechecks` job, with local execution through `act` and concurrency control that cancels a stale PR or
  feature-branch build.

### Modified Capabilities

None.

## Impact

- `operator/charts/helm/opensearch-service/value-profiles/*.yaml` (new).
- `.github/workflows/build.yml` and `.actrc` (new), `dev_build.yml`, `push.yml` and `matrix.sh` (removed),
  `run_tests.yaml` (updated).
- `.qubership/docker-build-config.cfg` (new).
- `AGENTS.md`.
