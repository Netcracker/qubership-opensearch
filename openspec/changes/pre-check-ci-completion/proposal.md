## Why

Renovate cannot merge its own pull requests: the `main` ruleset requires an approving review, and nothing approves
Renovate PRs after the required checks pass. Renovate also pins container base images to `@sha256:` digests and
raises digest-only PRs, which adds noise and keeps a pinned digest in `integration-tests/docker/Dockerfile` even
though the other Dockerfiles use plain tags.

The monitoring image still hardcodes `/usr/lib/python3.12/EXTERNALLY-MANAGED`. Python's version depends on the
Alpine release of the `telegraf` base image, so a base image bump that changes the Python version breaks the build.

The shared CI pre-check builds every component locally. The OpenSearch, OpenSearch Dashboards and monitoring
images are rebuilt from heavy upstream images on top of a third-party base, so a local build of them adds time
and flakiness without testing repository code in a meaningful way.

This completes the pre-check CI work in the same way as `qubership-rabbitmq` (commit `69d77ba`).

## What Changes

- Add `.github/workflows/renovate-approve.yaml`, a reusable (`workflow_call`) workflow, copied unchanged from
  `qubership-rabbitmq`. It approves a pull request opened by `renovate[bot]` only when every commit is authored by
  `renovate[bot]` and has a verified signature. Renovate then merges the PR itself on its next run.
- `renovate.json`: add `automergeType: pr`, `automergeStrategy: squash` and `platformAutomerge: false`. Add two
  `docker` package rules: `pinDigests: false`, and disable `digest` and `pinDigest` updates. The existing
  `extends`, the Go group rule and the `pipeline_branch` custom manager stay as they are.
- `integration-tests/docker/Dockerfile`: drop the `@sha256:` digest from `FROM`, keeping the `0.6.5` tag.
- `monitoring/docker/Dockerfile`: replace `rm /usr/lib/python3.12/EXTERNALLY-MANAGED` with
  `rm -f /usr/lib/python3*/EXTERNALLY-MANAGED`.
- `.qubership/docker-build-config.cfg`: add `"skip-local-build": true` to `qubership-opensearch-monitoring`,
  `qubership-opensearch-dashboard-2`, `qubership-opensearch-dashboard-3`, `qubership-docker-opensearch-2` and
  `qubership-docker-opensearch-3`.

Package mirror build ARGs (`APK_REPO`, `PIP_INDEX_URL`, `GOPROXY`) were already added by an earlier change. No
further mirror changes are needed. The OpenSearch, OpenSearch Dashboards, `tls-init`, `docker-transfer` and
`operator/dev-kit` Dockerfiles are not touched (see design).

**BREAKING:** No. Image names, tags, contexts, platforms and default `docker build` behaviour are unchanged. The
Helm chart is not touched.

## Capabilities

### New Capabilities

- `renovate-automerge`: Renovate PRs are approved by a guarded workflow and merged by Renovate. Container images
  use plain tags without digest pinning.
- `container-image-build`: the base image references and interpreter paths in the Dockerfiles, and which
  components the pre-check builds locally.

### Modified Capabilities

None.

## Impact

- `.github/workflows/renovate-approve.yaml` (new).
- `renovate.json`.
- `.qubership/docker-build-config.cfg`.
- `integration-tests/docker/Dockerfile`, `monitoring/docker/Dockerfile`.
