## Purpose

Keeps Dockerfiles buildable across base image updates and defines which components the shared pre-check builds
locally.

## ADDED Requirements

### Requirement: Plain Base Image Tags

Every `FROM` line in the repository Dockerfiles (excluding `charts/` and `apm_modules/`) SHALL reference its image
by tag only, without an `@sha256:` digest. `integration-tests/docker/Dockerfile` SHALL use
`ghcr.io/netcracker/qubership-docker-integration-tests:0.6.5`.

#### Scenario: Digest search

- **WHEN** the Dockerfiles are searched for `@sha256:`
- **THEN** no match is found

---

### Requirement: Version-Independent Interpreter Paths

Dockerfiles SHALL NOT hardcode a Python minor version in a filesystem path. `monitoring/docker/Dockerfile` SHALL
remove the PEP 668 marker with `rm -f /usr/lib/python3*/EXTERNALLY-MANAGED`.

#### Scenario: Base image ships another Python version

- **WHEN** the `telegraf` base image moves to an Alpine release with a different Python 3 version
- **THEN** the marker removal step still succeeds without a Dockerfile change

#### Scenario: Marker file absent

- **WHEN** the base image has no `EXTERNALLY-MANAGED` file
- **THEN** the step does not fail the build

---

### Requirement: Local Build Skipped for Repackaged Images

In `.qubership/docker-build-config.cfg`, the components `qubership-docker-opensearch-2`,
`qubership-docker-opensearch-3`, `qubership-opensearch-dashboard-2`, `qubership-opensearch-dashboard-3` and
`qubership-opensearch-monitoring` SHALL set `"skip-local-build": true`. The operator, transfer, TLS init, curator,
indices cleaner, dbaas adapter and integration test components SHALL NOT set it. Names, files, contexts,
changesets and platforms SHALL be unchanged.

#### Scenario: Local pre-check build

- **WHEN** the pre-check builds components locally
- **THEN** the OpenSearch, OpenSearch Dashboards and monitoring images are skipped and the other components are
  built

#### Scenario: CI image build

- **WHEN** the CI image build runs for a change to `docker-opensearch`
- **THEN** the OpenSearch images are still built and published as before

---

### Requirement: Package Mirror Arguments Preserved

The Dockerfiles that install packages from repository code (`operator`, `dbaas-adapter`, `curator` backup,
indices cleaner, integration tests and monitoring) SHALL keep their `APK_REPO`, `PIP_INDEX_URL` and `GOPROXY`
build arguments with defaults that leave a plain `docker build` unchanged.

#### Scenario: Plain build

- **WHEN** an image is built without `--build-arg`
- **THEN** the base image's package repositories and the public indexes are used
