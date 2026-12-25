# Spec Delta

## Purpose

Prevents stale storage-size deploy parameters from being applied on top of PVCs that an external PVC resizer job has replaced, and clears the job's `pvc-changed-by-job-from` marker from the PVCs afterwards.

## ADDED Requirements

### Requirement: Helm render fails on stale PVC size

When an existing PVC of the release (master, data, arbiter, snapshots or curator) carries the `pvc-changed-by-job-from` annotation and its requested storage differs from the chart value for it, the render SHALL fail with the error `PVC <name> size after resize job is <actual-size> but <parameter> is <chart-size>`. Sizes are compared as strings, as storage is always given in `Gi`.

#### Scenario: Annotated PVC with stale chart value

- **WHEN** PVC `pvc-opensearch-0` has the annotation `pvc-changed-by-job-from: 10Gi`, requests `5Gi`, and `opensearch.master.persistence.size` is `10Gi`
- **THEN** `helm upgrade` fails at render time with `PVC pvc-opensearch-0 size after resize job is 5Gi but opensearch.master.persistence.size is 10Gi`

#### Scenario: Annotated PVC with matching chart value

- **WHEN** an annotated PVC requests `5Gi`, the chart value for its role is `5Gi` and `resourceMigration.enabled` is `true`
- **THEN** the render succeeds

#### Scenario: PVC without the annotation

- **WHEN** a PVC does not carry the annotation, whatever its size
- **THEN** the guard does not fail the render and existing behavior is unchanged

#### Scenario: Larger or smaller replacement

- **WHEN** the job replaced a PVC with a size larger or smaller than the previous one and the chart value still holds the previous size
- **THEN** the render fails in both directions

#### Scenario: Failed render does not reach the operator

- **WHEN** the guard fails the render
- **THEN** no release manifests, including the `OpenSearchService` CR, are applied and the operator sees no change

### Requirement: One render failure reports every stale PVC

When several PVCs of the release have a stale chart value, the render SHALL fail once with an error that contains the
message `PVC <name> size after resize job is <actual-size> but <parameter> is <chart-size>` for each of them, separated
by `; `.

#### Scenario: Stale values for several components

- **WHEN** annotated PVC `pvc-opensearch-0` and the annotated curator PVC both request a size that differs from their
  chart values
- **THEN** a single render failure names both PVCs, with the actual size, parameter and chart value of each

#### Scenario: One stale value

- **WHEN** exactly one annotated PVC differs from its chart value and `resourceMigration.enabled` is `true`
- **THEN** the error message is `PVC <name> size after resize job is <actual-size> but <parameter> is <chart-size>`
  with nothing appended

### Requirement: Helm render fails when the annotation cannot be removed

When `resourceMigration.enabled` is `false` and at least one PVC that the guard checks carries the
`pvc-changed-by-job-from` annotation, the render SHALL fail, whether or not the sizes match. The error SHALL name all
those PVCs and be part of the same failure as any size mismatches, separated from them by `; `.

#### Scenario: Matching sizes with resource migration disabled

- **WHEN** `resourceMigration.enabled` is `false` and annotated PVCs `pvc-opensearch-0` and `pvc-opensearch-1` request the chart value
- **THEN** the render fails with `resourceMigration.enabled must be true to remove annotation pvc-changed-by-job-from from PVC(s) pvc-opensearch-0, pvc-opensearch-1`

#### Scenario: Stale size with resource migration disabled

- **WHEN** `resourceMigration.enabled` is `false` and an annotated PVC requests a size that differs from the chart value
- **THEN** one render failure contains both the size mismatch and the resource migration error

#### Scenario: Resource migration disabled without annotated PVCs

- **WHEN** `resourceMigration.enabled` is `false` and no PVC that the guard checks carries the annotation
- **THEN** the guard does not fail the render

### Requirement: Guard applies only to the release's own PVCs

The render guard SHALL check only PVCs of the release: those of its OpenSearch StatefulSets (`pvc-<statefulset>-<ordinal>`, for ordinals below the replica count) and the snapshots and curator PVCs the chart creates. It SHALL NOT fail on other PVCs, on claims supplied by the user, or when no cluster is reachable for lookup.

#### Scenario: Sibling StatefulSet with a common name prefix

- **WHEN** an annotated data PVC `pvc-opensearch-data-0` exists and the master StatefulSet is `opensearch`
- **THEN** the data PVC is compared only against `opensearch.data.persistence.size`, not the master size

#### Scenario: Snapshots and curator PVCs

- **WHEN** the annotated snapshots PVC requests `5Gi` and `opensearch.snapshots.size` is `10Gi` (or the annotated curator PVC requests `1Gi` and `curator.storage.size` is `2Gi`)
- **THEN** the render fails naming that PVC

#### Scenario: User-supplied claim

- **WHEN** `opensearch.snapshots.persistentVolumeClaim` or `curator.storage.persistentVolumeClaim` is set, or a role uses `persistence.existingClaim` without static Persistent Volumes, so the chart does not create the PVC
- **THEN** the guard does not check that claim

#### Scenario: Render without a cluster

- **WHEN** the chart is rendered with `helm template` or `--dry-run` without cluster access
- **THEN** no PVC is found, the guard is skipped and the render is not affected

#### Scenario: External OpenSearch or persistence disabled

- **WHEN** `global.externalOpensearch.enabled` is true, or persistence is disabled for a role
- **THEN** the guard performs no check for that scope

### Requirement: Resource migrator removes the annotation

When `resourceMigration.enabled` is `true`, the resource migrator pre-install/pre-upgrade hook job SHALL remove the
`pvc-changed-by-job-from` annotation from the PVCs in the release namespace without comparing sizes, leaving all other
annotations and the PVC spec unchanged. The operator SHALL NOT change the annotation.

#### Scenario: Annotated PVC

- **WHEN** the job runs and an OpenSearch PVC carries `pvc-changed-by-job-from` and other annotations
- **THEN** only `pvc-changed-by-job-from` is removed

#### Scenario: Annotated PVC the guard does not check

- **WHEN** an annotated PVC in the release namespace is outside the guard's scope, for example its ordinal is at or above the replica count
- **THEN** the job removes its annotation too

#### Scenario: No annotated PVC

- **WHEN** the job runs and no PVC carries the annotation
- **THEN** no cleanup patch is issued and the job continues with its other steps

#### Scenario: Failed render keeps the annotation

- **WHEN** the guard fails the render
- **THEN** the hook job does not run and every annotation stays on its PVC

#### Scenario: Operator reconciles before the upgrade

- **WHEN** the operator reconciles after the resizer job finished and before the next Helm upgrade
- **THEN** the annotation stays on the PVCs and the upgrade is still checked

#### Scenario: Patch failure

- **WHEN** the job cannot list the PVCs or remove the annotation from one of them
- **THEN** the job fails and the release is not upgraded

#### Scenario: Resource migration disabled

- **WHEN** `resourceMigration.enabled` is `false`
- **THEN** no job removes the annotation, and the guard rejects the deployment while a PVC it checks carries it

### Requirement: Annotation removal does not depend on StatefulSets

The job SHALL remove the annotation whether the OpenSearch StatefulSets are scaled to 0 replicas, as left by the resizer
job, or do not exist.

#### Scenario: StatefulSets scaled to zero

- **WHEN** all OpenSearch StatefulSets have 0 replicas and their PVCs carry the annotation
- **THEN** the annotations are removed without waiting for pods to start

#### Scenario: No OpenSearch StatefulSets

- **WHEN** OpenSearch is external and the annotated curator PVC exists
- **THEN** the annotation is removed from the curator PVC
