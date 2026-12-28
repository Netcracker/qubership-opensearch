# Design: pre-check CI completion

## Context

`qubership-rabbitmq` commit `69d77ba` completed the pre-check CI work for that repository: package mirror build
ARGs, digest-free base images, Renovate automerge with a guarded approve workflow, and `skip-local-build` for
images that repackage third-party software. This repository already has the mirror ARGs (commit `2e0e425`), so
only the remaining parts are applied here.

## Decisions

### Approve in a reusable workflow, merge from Renovate

`renovate-approve.yaml` is a `workflow_call` workflow, copied byte-for-byte from `qubership-rabbitmq` so that the
two repositories share one definition. It runs only when the PR author is `renovate[bot]`. It lists the PR commits
through the API and approves only if every commit is authored by `renovate[bot]` and has a verified signature. A
commit author is just an email that anyone with write access can set, so the signature check is needed. The job
has `pull-requests: write`; the workflow default is `contents: read`.

`platformAutomerge: false` with `automergeType: pr` and `automergeStrategy: squash` makes Renovate merge the PR
itself on its next run after approval, instead of relying on GitHub auto-merge.

The workflow is added but not yet called. A PR test or build workflow calls it after all required checks pass;
wiring it is left to that workflow, as in `qubership-rabbitmq`.

### No digest pinning

`pinDigests: false` for the `docker` datasource keeps plain tags in `FROM` lines, overriding presets in
`extends` that enable pinning. `digest` and `pinDigest` update types are disabled, so Renovate does not open
digest-only PRs. The only pinned `FROM` (`integration-tests/docker/Dockerfile`) loses its digest to match.

### Interpreter path glob

The monitoring image takes Python from the Alpine release of the `telegraf` base image. `rm -f
/usr/lib/python3*/EXTERNALLY-MANAGED` works for any Python 3 version and does not fail if the file is absent,
following the `customize-dockerfile-registries` skill rule against hardcoded interpreter paths.

### Dockerfile scope (customize-dockerfile-registries skill)

| Dockerfile | Result |
| --- | --- |
| `operator/Dockerfile`, `dbaas-adapter/docker/Dockerfile`, `curator/docker/backup-docker/Dockerfile`, `curator/opensearch_indices_cleaner/docker/Dockerfile` | Already compliant (`APK_REPO`, `PIP_INDEX_URL`, `GOPROXY`, header comment). No change. The existing `ENV GOSUMDB=off` lives only in the Go builder stages, which are not shipped, so it is left as is. |
| `integration-tests/docker/Dockerfile` | Already compliant. Digest dropped from `FROM`. |
| `monitoring/docker/Dockerfile` | Already compliant. Hardcoded `python3.12` path replaced with a glob. |
| `docker-opensearch/2x/docker/Dockerfile`, `docker-opensearch/3x/docker/Dockerfile` | Skipped: upstream `opensearchproject/opensearch` base, `yum`, upstream plugins and jars. Only shell scripts and configs sit beside the Dockerfile. No APK, APT or pip. |
| `docker-opensearch-dashboard/2x/Dockerfile`, `docker-opensearch-dashboard/3x/Dockerfile` | Skipped: upstream `opensearch-dashboards` base, `yum`, npm tarballs and an entrypoint script. No code. |
| `tls-init/docker/Dockerfile` | Skipped: `alpine` plus `apk add` and one shell script. No code. |
| `docker-transfer/Dockerfile` | Skipped: `FROM scratch`, copies charts and docs. No package manager. |
| `operator/dev-kit/Dockerfile` | Skipped: developer tool image (`operator-sdk` base, `microdnf`), not built by CI. |

### `skip-local-build` components

Marked, following `qubership-rabbitmq` (server images and the Telegraf monitoring image):

- `qubership-docker-opensearch-2` and `-3`: repackage the upstream OpenSearch image with plugins.
- `qubership-opensearch-dashboard-2` and `-3`: repackage the upstream OpenSearch Dashboards image.
- `qubership-opensearch-monitoring`: Telegraf base with Python exec scripts, the same as RabbitMQ's monitoring
  image.

Not marked: the operator, dbaas-adapter, curator and indices cleaner (they compile or install repository code),
integration tests and transfer (not marked in `qubership-rabbitmq` either), and `tls-init` (a small helper image,
like RabbitMQ's performance-tests image, which is not marked).

## Risks and trade-offs

- Without digests, a base image tag that is re-pushed upstream changes the build silently. Tags are explicit
  versions, and the images are rebuilt and scanned in CI.
- Components with `skip-local-build` are not built by the local pre-check, so a defect in them shows up only in
  the CI image build.
- Until a PR workflow calls `renovate-approve.yaml`, Renovate PRs still need a manual approval.
