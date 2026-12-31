# Proposal

## Why

Ticket: CPCAP-6937.

An external PVC resizer job can replace OpenSearch PVCs with a new size (larger **or smaller**) and records the previous size in the `pvc-changed-by-job-from` annotation on each PVC. It leaves every Deployment and StatefulSet in the namespace scaled to 0; the rolling-update deployment then has to bring the pods back, and it must do so with the size parameters already set to the **new** size.

If a deploy parameter still holds the old size, the next Helm upgrade or operator reconcile runs against a stale value:

- the operator sees `desired > current` on a PVC the job just shrank and tries to "resize" it again (`requestPVCStorage`), or hits the "shrinking is forbidden" error for the opposite mismatch;
- Helm renders a PVC/StatefulSet size that disagrees with the real volume.

Today nothing connects the annotation to the chart, so the stale value is only discovered after damage is done. The annotation is also never cleaned up, so it would stay forever.

## What Changes

- **Helm render guard**: the chart looks up by name the existing PVCs of the release (for StatefulSets, the ordinals below the replica count) — master, data, arbiter, **snapshots** (`pvc-<fullname>-snapshots`) and **curator** (`pvc-<fullname>-curator`) — and **fails the render** when a PVC carries the `pvc-changed-by-job-from` annotation and its `spec.resources.requests.storage` differs from the corresponding chart value (`opensearch.master|data|arbiter.persistence.size`, `opensearch.snapshots.size`, `curator.storage.size`). Claims supplied by the user (`opensearch.snapshots.persistentVolumeClaim`, `curator.storage.persistentVolumeClaim`) are not checked. The error names the PVC, its actual size and the chart parameter with its value. Sizes are compared as plain strings, since storage is always given in `Gi`. Because a mismatching release never renders, the new CR and workloads never reach the operator.
- **One place for the check**: the guard runs **once**, from the `OpenSearchService` CR template (`templates/operator/cr.yaml`), and a failed render reports **every** stale PVC in one error.
- **Cleanup in the resource migrator**: the `resource-migrator` pre-install/pre-upgrade hook job removes the `pvc-changed-by-job-from` annotation from the PVCs in the release namespace. The job runs only after the chart has rendered, so the annotation is removed only by an upgrade whose size parameters passed the check. It does no size check itself and does not depend on StatefulSets or their replica count.
- **Guard requires the cleanup**: with `resourceMigration.enabled: false` nothing removes the annotation, so the render also **fails** when a PVC that the guard checks carries it, whatever its size. The error does not name the PVCs and is reported together with any size mismatches. Installations without annotated PVCs can keep the job disabled.
- **No operator change**: the operator does not read or change the annotation.
- Docs: `docs/public/installation.md` (PVC resizer job section) and a troubleshooting entry describing the failure message and how to fix it.

No CRD, API or RBAC change, and no behavior change for installations whose PVCs do not carry the annotation. The cleanup follows the existing `resourceMigration.enabled` parameter (default `true`): with the job disabled, a deployment with annotated PVCs is rejected until the job is enabled or the annotation is removed by hand.

## Capabilities

### New Capabilities

- `pvc-resizer-annotation-guard`: Rejection at Helm render time of stale size parameters, or of a disabled resource migrator, for PVCs changed by the external resizer job (`pvc-changed-by-job-from` annotation), and removal of that annotation by the resource migrator hook job.

### Modified Capabilities

<!-- None. openspec/specs/ has no existing capabilities; the existing PVC expansion behavior is not captured as a spec and is not changed for non-annotated PVCs. -->

## Impact

- **Helm chart** (`operator/charts/helm/opensearch-service`): the PVC check helper in `templates/_helpers.tpl`, included once from `templates/operator/cr.yaml`; no calls from the PVC and StatefulSet templates. Relies on Helm `lookup`, so the check is skipped for `helm template`/`--dry-run` without a cluster.
- **Resource migrator** (`templates/pre-deploy/resource-migrator-job.yaml`): new cleanup step, using the PVC `get/list/patch` RBAC the job already has.
- **Operator**: no change.
- **Tests/Docs**: `docs/public/installation.md`, `docs/public/troubleshooting.md`; `helm template` verification with `example.yaml`/`external.yaml` plus a simulated annotated PVC; a Robot test cannot simulate the resizer job (see tasks).
