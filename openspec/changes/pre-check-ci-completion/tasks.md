## 1. Renovate automerge

- [x] 1.1 Copy `.github/workflows/renovate-approve.yaml` byte-for-byte from `qubership-rabbitmq`
- [x] 1.2 Add `automergeType`, `automergeStrategy` and `platformAutomerge` to `renovate.json`
- [x] 1.3 Add the `docker` package rules: `pinDigests: false`, and disable `digest` and `pinDigest` updates
- [x] 1.4 Keep the existing `extends`, the Go group rule and the `pipeline_branch` custom manager

> Covers: Guarded Renovate Approval, Renovate Merges Its Own PRs, No Container Digest Pinning

---

## 2. Dockerfiles

- [x] 2.1 Apply the `customize-dockerfile-registries` scope gate to every Dockerfile and record skipped ones in
      `design.md`
- [x] 2.2 Drop the `@sha256:` digest from `integration-tests/docker/Dockerfile`
- [x] 2.3 Replace the hardcoded `python3.12` path in `monitoring/docker/Dockerfile` with a glob
- [x] 2.4 Keep the CRLF line endings of the edited Dockerfiles

> Covers: Plain Base Image Tags, Version-Independent Interpreter Paths

---

## 3. Pre-check build configuration

- [x] 3.1 Add `"skip-local-build": true` to the OpenSearch, OpenSearch Dashboards and monitoring components in
      `.qubership/docker-build-config.cfg`

> Covers: Local Build Skipped for Repackaged Images

---

## 4. Verification

- [x] 4.1 `renovate.json` and `.qubership/docker-build-config.cfg` parse as JSON
- [x] 4.2 `openspec validate pre-check-ci-completion --strict` passes
