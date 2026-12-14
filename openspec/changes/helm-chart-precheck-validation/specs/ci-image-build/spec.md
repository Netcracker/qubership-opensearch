# Specification: ci-image-build

## Overview

Defines how container images are built and published from this repository, and how they are built locally.

## ADDED Requirements

### Requirement: Shared Build Workflow

Images SHALL be built by `.github/workflows/build.yml`, which calls
`Netcracker/platform-ci-toolkit/.github/workflows/docker-buildx.yml`. The call SHALL be pinned to a full commit
SHA. The caller SHALL grant only `contents: read` and `packages: write`, and the workflow SHALL declare
`permissions: contents: read` at the top level.

The repository SHALL NOT contain `dev_build.yml`, `push.yml` or `.github/scripts/matrix.sh`.

#### Scenario: Push or pull request

- **WHEN** a push or pull request changes paths outside the ignored documentation and agent paths
- **THEN** `build.yml` starts and builds the components whose `changeset` matches the changed files

#### Scenario: Documentation-only change

- **WHEN** a push changes only paths listed in `paths-ignore`
- **THEN** `build.yml` does not start

### Requirement: Component Configuration

The components SHALL be defined in `.qubership/docker-build-config.cfg`. Each component SHALL name its image,
Dockerfile, build context and the `changeset` paths that trigger a rebuild. Image names, Dockerfiles, contexts
and platforms SHALL stay the same as before the migration.

#### Scenario: Component rebuilt on its own change

- **WHEN** a file under a component's `changeset` path changes
- **THEN** that component is built

### Requirement: Manual Dispatch Inputs

`build.yml` SHALL accept `workflow_dispatch` inputs `publish_docker`, `dry-run`, `tags` and `replace-symbol` and
SHALL forward them to the shared workflow. A dispatch with `dry-run` true SHALL NOT publish images.

#### Scenario: Dry run

- **WHEN** the workflow is dispatched with `dry-run` true
- **THEN** images are built and nothing is pushed to the registry

### Requirement: Dependent Workflows

Workflows that wait for the image build SHALL reference `build.yml`.

#### Scenario: Tests wait for the build

- **WHEN** `run_tests.yaml` waits for the image workflow
- **THEN** it waits for `build.yml`

### Requirement: Local Build with act

The repository SHALL contain a root `.actrc` selecting `.github/workflows/build.yml`, the job
`multiplatform_build`, the runner architecture `linux/amd64` and an Ubuntu runner image. Running `act` from the
repository root SHALL build the affected components as local `linux/amd64` images and SHALL NOT log in to or
push to a registry.

#### Scenario: Run act

- **WHEN** a developer runs `act` from the repository root with Docker available
- **THEN** the changed components are built and loaded into the local Docker daemon
