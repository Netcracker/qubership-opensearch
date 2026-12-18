# Proposal

## Why

An external PVC resizer job can replace OpenSearch PVCs with a new size (larger **or smaller**) and records the previous size in the `pvc-changed-by-job-from` annotation on each PVC. It leaves every Deployment and StatefulSet in the namespace scaled to 0; the rolling-update deployment then has to bring the pods back, and it must do so with the size parameters already set to the **new** size.

If a deploy parameter still holds the old size, the next Helm upgrade or operator reconcile runs against a stale value:

- the operator sees `desired > current` on a PVC the job just shrank and tries to "resize" it again (`requestPVCStorage`), or hits the "shrinking is forbidden" error for the opposite mismatch;
- Helm renders a PVC/StatefulSet size that disagrees with the real volume.

Today nothing connects the annotation to the chart, so the stale value is only discovered after damage is done. The annotation is also never cleaned up, so it would stay forever.

## What Changes

- **Helm render guard**: the chart looks up the existing PVCs of the release — master, data, arbiter, **snapshots** (`pvc-<fullname>-snapshots`) and **curator** (`pvc-<fullname>-curator`) — and **fails the render** when a PVC carries the `pvc-changed-by-job-from` annotation and its `spec.resources.requests.storage` differs from the corresponding chart value (`opensearch.master|data|arbiter.persistence.size`, `opensearch.snapshots.size`, `curator.storage.size`). Claims supplied by the user (`opensearch.snapshots.persistentVolumeClaim`, `curator.storage.persistentVolumeClaim`) are not checked. The error names the PVC, its actual size and the chart parameter with its value. Sizes are compared as plain strings, since storage is always given in `Gi`. Because a mismatching release never renders, the new CR and workloads never reach the operator.
- **Operator cleanup**: the operator removes the `pvc-changed-by-job-from` annotation from the PVCs of the release (StatefulSet PVCs, snapshots and curator). It does no size check first — the Helm guard has already guaranteed that parameters match the volumes.
- **Operator works with scaled-to-0 StatefulSets**: PVC discovery for the cleanup does not depend on the StatefulSet replica count, because the job leaves it at 0.
- Docs: `docs/public/installation.md` (PVC resizer job section) and a troubleshooting entry describing the failure message and how to fix it.

No CRD or API change, and no behavior change for installations whose PVCs do not carry the annotation.

## Capabilities

### New Capabilities

- `pvc-resizer-annotation-guard`: Rejection of stale size parameters at Helm render time for PVCs changed by the external resizer job (`pvc-changed-by-job-from` annotation), and operator-driven removal of that annotation.

### Modified Capabilities

<!-- None. openspec/specs/ has no existing capabilities; the existing PVC expansion behavior is not captured as a spec and is not changed for non-annotated PVCs. -->

## Impact

- **Helm chart** (`operator/charts/helm/opensearch-service`): new helpers in `templates/_helpers.tpl` (PVC check) and a call to the check from each role's PVC and StatefulSet template (`master|data|arbiter-pvc.yaml`, `master|data|arbiter-sts.yaml`) and from `snapshots-pvc.yaml` and `curator/curator-pvc.yaml`. Relies on Helm `lookup`, so the check is skipped for `helm template`/`--dry-run` without a cluster.
- **Operator**: `operator/controllers/opensearch_reconciler.go` (new annotation cleanup step in `Reconcile`, using the PVC `get/list/patch` RBAC the operator role already has) and unit tests (`-tags unit`). No CRD/types change.
- **Tests/Docs**: `docs/public/installation.md`, `docs/public/troubleshooting.md`; `helm template` verification with `example.yaml`/`external.yaml` plus a simulated annotated PVC; a Robot test cannot simulate the resizer job (see tasks).
