## Purpose

Lets Renovate pull requests merge without a manual review once the required checks pass, while keeping container
image references as plain tags.

## ADDED Requirements

### Requirement: Guarded Renovate Approval

The repository SHALL provide `.github/workflows/renovate-approve.yaml`, triggered only by `workflow_call`, with
top-level `permissions: contents: read`. Its `approve` job SHALL run only when the pull request author is
`renovate[bot]` and SHALL be granted `pull-requests: write`. The job SHALL approve the pull request only when every
commit in it is authored by `renovate[bot]` and has a verified signature. The file SHALL be identical to the one in
`qubership-rabbitmq`.

#### Scenario: Renovate PR with verified commits

- **WHEN** the workflow is called for a pull request opened by `renovate[bot]`
- **AND** every commit is authored by `renovate[bot]` with a verified signature
- **THEN** the pull request is approved

#### Scenario: Renovate PR with a foreign or unsigned commit

- **WHEN** the workflow is called for a pull request opened by `renovate[bot]`
- **AND** a commit is authored by another user or has no verified signature
- **THEN** the workflow lists the rejected commits, does not approve, and ends successfully

#### Scenario: Pull request from another author

- **WHEN** the workflow is called for a pull request not opened by `renovate[bot]`
- **THEN** the `approve` job is skipped

---

### Requirement: Renovate Merges Its Own PRs

`renovate.json` SHALL set `automergeType` to `pr`, `automergeStrategy` to `squash` and `platformAutomerge` to
`false`. The existing `extends`, the Go group rule and the `pipeline_branch` custom manager SHALL be kept.

#### Scenario: Approved automerge PR

- **WHEN** a Renovate PR eligible for automerge is approved and its checks pass
- **THEN** Renovate squash-merges it on its next run, without GitHub platform auto-merge

---

### Requirement: No Container Digest Pinning

`renovate.json` SHALL contain a package rule for the `docker` datasource with `pinDigests: false`, and a package
rule for the `docker` datasource that disables the `digest` and `pinDigest` update types.

#### Scenario: Renovate scans a Dockerfile

- **WHEN** Renovate processes a `FROM` line with a plain tag
- **THEN** it does not add a `@sha256:` digest and does not open a digest-only pull request

#### Scenario: New image version

- **WHEN** a new tag of a base image is published
- **THEN** Renovate can still open a version update pull request
