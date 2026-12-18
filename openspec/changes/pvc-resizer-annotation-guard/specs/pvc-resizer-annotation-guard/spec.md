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

- **WHEN** an annotated PVC requests `5Gi` and the chart value for its role is `5Gi`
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

### Requirement: Guard applies only to the release's own PVCs

The render guard SHALL check only PVCs of the release: those of its OpenSearch StatefulSets (`pvc-<statefulset>-<ordinal>`) and the snapshots and curator PVCs the chart creates. It SHALL NOT fail on other PVCs, on claims supplied by the user, or when no cluster is reachable for lookup.

#### Scenario: Sibling StatefulSet with a common name prefix

- **WHEN** an annotated data PVC `pvc-opensearch-data-0` exists and the master StatefulSet is `opensearch`
- **THEN** the data PVC is compared only against `opensearch.data.persistence.size`, not the master size

#### Scenario: Snapshots and curator PVCs

- **WHEN** the annotated snapshots PVC requests `5Gi` and `opensearch.snapshots.size` is `10Gi` (or the annotated curator PVC requests `1Gi` and `curator.storage.size` is `2Gi`)
- **THEN** the render fails naming that PVC

#### Scenario: User-supplied claim

- **WHEN** `opensearch.snapshots.persistentVolumeClaim` or `curator.storage.persistentVolumeClaim` is set, so the chart does not create the PVC
- **THEN** the guard does not check that claim

#### Scenario: Render without a cluster

- **WHEN** the chart is rendered with `helm template` or `--dry-run` without cluster access
- **THEN** no PVC is found, the guard is skipped and the render is not affected

#### Scenario: External OpenSearch or persistence disabled

- **WHEN** `global.externalOpensearch.enabled` is true, or persistence is disabled for a role
- **THEN** the guard performs no check for that scope

### Requirement: Operator removes the annotation

When the operator reconciles, it SHALL remove the `pvc-changed-by-job-from` annotation from the PVCs of the release (OpenSearch StatefulSet PVCs, snapshots PVC, curator PVC) without comparing sizes, leaving all other annotations and the PVC spec unchanged.

#### Scenario: Annotated PVC

- **WHEN** an OpenSearch PVC carries `pvc-changed-by-job-from` and other annotations
- **THEN** only `pvc-changed-by-job-from` is removed

#### Scenario: Idempotent cleanup

- **WHEN** the operator reconciles a PVC without the annotation
- **THEN** no patch is issued and no error is raised

#### Scenario: Unrelated PVCs untouched

- **WHEN** a PVC does not belong to the release (for example another application's PVC in the namespace)
- **THEN** the operator does not modify it

### Requirement: Annotation removal works with scaled-down StatefulSets

The operator SHALL find and clean annotated PVCs even when their StatefulSets are scaled to 0 replicas, as left by the resizer job.

#### Scenario: StatefulSets scaled to zero

- **WHEN** all OpenSearch StatefulSets have 0 replicas and their PVCs carry the annotation
- **THEN** the annotations are removed without waiting for pods to start
