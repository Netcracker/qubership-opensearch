# Design

## Context

See proposal.md for motivation. Observed current state:

- **Chart sizes**: master/data/arbiter sizes come from `opensearch.<role>.persistence.size`. Data and arbiter StatefulSets (`data-sts.yaml`, `arbiter-sts.yaml`) put it straight into `volumeClaimTemplates`; the master StatefulSet uses `opensearch.stsStorage` (`_helpers.tpl`), which `lookup`s the existing StatefulSet because `volumeClaimTemplates` is immutable. `master-pvc.yaml`/`data-pvc.yaml`/`arbiter-pvc.yaml` render static-PV PVCs named `pvc-<sts>-<index>`.
- **Guard**: `opensearch.pvcResizerGuard` (`_helpers.tpl`) builds the list of the release's PVC names, `lookup`s each by name and calls `fail` once with every mismatch. It is included once, from `cr.yaml`.
- `templates/operator/cr.yaml` has no condition around it, so it renders in every install mode, including external OpenSearch. It already holds chart-wide `fail` validations at the top.
- **Operator resize**: `OpenSearchReconciler.Reconcile` (`opensearch_reconciler.go`) calls `reconcileOpenSearchPVCSize` → `resizeOpenSearchReplicaPVC` for the **master** StatefulSet only. It iterates `ordinal := replicas-1 … 0` (so a StatefulSet at 0 replicas is skipped), expands the PVC when `desired > current`, and errors with "PVC shrinking is forbidden" when `desired < current`. The operator role already has `get/list/patch` on PVCs.
- **Annotation cleanup**: `remove_resizer_annotation` in the resource migrator job script. The operator has no code for the annotation.
- **Resource migrator**: `templates/pre-deploy/resource-migrator-job.yaml` is a `pre-install`/`pre-upgrade` hook, rendered when `resourceMigration.enabled` (default `true`). It runs a shell script with `kubectl` and `jq`; its Role already has `get/list/patch` on PVCs. Helm renders all templates before it runs hooks. The script exits early when no StatefulSet names are configured.
- `lookup` is a Helm feature already used in the chart (`opensearch.stsStorage`, `opensearch.currentVersion`); it returns empty without a cluster.

## Goals / Non-Goals

**Goals:**
- Fail fast, at render time, when a resizer-changed PVC disagrees with the chart value, so a stale value never reaches the CR or the operator.
- Run the check from one place and report all stale PVCs at once.
- Remove the marker annotation from the PVCs via the resource migrator job, only after the check has passed.
- Reject a deployment of annotated PVCs when the job that removes the annotation is disabled.
- Stay backward compatible: no behavior change without the annotation; no CRD/API change.

**Non-Goals:**
- Implementing or invoking the PVC resizer job, or restoring StatefulSet/Deployment replicas.
- Any size check or guard in the operator, and any change to its existing expansion/shrink logic (the Helm guard is the single gate).
- Checking PVCs with an ordinal at or above the replica count.
- Making the check work without cluster access (`helm template`, Argo CD rendering).
- Validating the annotation value (previous size) beyond showing it in the error message.
- A values toggle to disable the guard (see Open Questions).

## Decisions

**1. One helper, called once from `cr.yaml`.**
`opensearch.pvcResizerGuard` takes the root context, builds the whole list of (PVC name, chart size, parameter name), `lookup`s each PVC by name and compares. It is included at the top of `cr.yaml`, next to the other `fail` checks; a `fail` in any template aborts the whole release, so nothing is applied. The PVC and StatefulSet templates do not call it.
*Why*: one place to read and change; no duplicate check for static-PV installs. *Alternatives*: a call next to each size (the first iteration of this change, spread over eight templates); five per-component calls from `cr.yaml` (checks stay separate); a render-only template (not in the CR); a pre-deploy hook Job (error only in Job logs, needs its own RBAC and pod); a `lookup` of all PVCs in the namespace (reads PVCs that are not the release's).

**2. The conditions move into the helper.** Each is the union of the conditions of the calls it replaces. StatefulSet PVC names are `pvc-<sts>-<ordinal>` for ordinals below the replica count; `opensearch.statefulSetPvcs` builds them for one StatefulSet.

| PVCs | Checked when | Chart parameter |
|---|---|---|
| master | not external, `master.enabled`, `master.persistence.enabled`, and no `existingClaim` or `persistentVolumes` set | `opensearch.master.persistence.size` |
| data | `opensearch.useDataNodes`, `data.persistence.enabled`, and no `existingClaim` or `persistentVolumes` set | `opensearch.data.persistence.size` |
| arbiter | not external, `arbiter.enabled`, `arbiter.persistence.enabled`, and no `existingClaim` or `persistentVolumes` set | `opensearch.arbiter.persistence.size` |
| `pvc-<fullname>-snapshots` | not external, `snapshots.enabled`, no `persistentVolumeClaim`, S3 disabled | `opensearch.snapshots.size` (default `1Gi`) |
| `pvc-<fullname>-curator` | `curator.enabled`, snapshots disabled or on S3, no `storage.persistentVolumeClaim` | `curator.storage.size` (default `1Gi`) |

Curator is not gated on external OpenSearch, matching `curator-pvc.yaml`.

**3. Plain string comparison of sizes.**
The PVC's `spec.resources.requests.storage` is compared with the chart value as strings. Storage sizes are always given in `Gi`, so no quantity parsing is needed. *Alternative*: a quantity-to-bytes helper so `5Gi` equals `5120Mi` — rejected as unnecessary complexity.

**4. Collect mismatches, then `fail` once.** Each mismatch reads `PVC <name> size after resize job is <actual> but <parameter> is <chart-size>`; each error starts on a new line. The message names the PVC, the actual request, the chart parameter and its value; the user sets the parameter to the actual size and re-runs.

**5. The resource migrator removes the annotation; the operator does not.**
A new step in the job script lists the PVCs of the release namespace, selects those that have the annotation with `jq`, and merge-patches each with the annotation key set to `null`. It runs before the script's early exit for an empty StatefulSet list, so it does not depend on StatefulSets. A failed list or patch exits non-zero, like the other steps. No size comparison. OpenSearch is the only service deployed in its namespace, so the PVCs are not filtered by name. The operator has no annotation code: the cleanup that an earlier iteration of this change added there (`removePVCResizerAnnotation`) was removed.
*Why*: the hook runs only after a successful render, so the annotation cannot disappear before the guard has seen it. *Alternatives*: keep it in the operator (any reconcile between the resizer job and the Helm upgrade removes the annotation and leaves that upgrade unchecked); a separate hook job (another pod and RBAC for one step); a `post-upgrade` hook (keeps the check on a retry after a failed apply, but is not the resource migrator).

**6. A disabled resource migrator fails the guard, only for annotated PVCs.**
While it loops over the PVCs, the helper sets a flag if any of them is annotated. If the flag is set and `.Values.resourceMigration.enabled` is false (the same condition that leaves the job out), it appends one error, without PVC names, to the mismatch errors, so the single `fail` reports everything.
*Why*: without the job the annotation stays, and a later intended size change would be rejected as stale. *Alternatives*: fail whenever the parameter is false (breaks every installation that has the job disabled today, with no annotated PVC to clean up); remove the annotation in a job of its own that ignores the parameter (another job and RBAC, for users who turned the migration off).

## Risks / Trade-offs

- [`lookup` returns nothing in `helm template`/`--dry-run`/ArgoCD-style plain render] → the guard is effective only on real `helm upgrade/install`. Accepted.
- [The hook removes the annotation before the release is applied; if the apply then fails, the next upgrade is not checked] → Accepted: the failed upgrade already passed the check with its values.
- [With `resourceMigration.enabled: false`, removing the annotation by hand before the upgrade takes that PVC out of the size check] → The error asks to enable the job; the docs also ask to check the size parameters before removing the annotation with `kubectl annotate pvc <name> pvc-changed-by-job-from-`.
- [A deployment that keeps the job disabled and has annotated PVCs was accepted with matching sizes and is now rejected] → Intended. Without annotated PVCs nothing changes.
- [Argo CD renders without `lookup` and runs the job as a PreSync hook, so the annotation is removed although nothing was checked] → Accepted.
- [The job removes the annotation from every annotated PVC in the namespace, including PVCs the guard did not check: ordinals at or above the replica count, user-supplied claims, roles with persistence disabled] → Accepted. A later scale-up reuses such a PVC with its actual size and without a check.
- [The guard's conditions live away from the templates that create the PVCs and can drift] → Comment in the helper naming those templates; verify the checked list across the value variants in tasks.md.
- [Wrapping `cr.yaml` in a condition later would silently disable the check] → Comment at the include.
- [The include line could change the whitespace of the rendered CR] → Compare `helm template` output before and after.
- [String comparison treats equal quantities in different notation (`5Gi` vs `5120Mi`) as different] → sizes are always given in `Gi`, so this is accepted.
- [Master `volumeClaimTemplates` still holds the old size after the job] → Kubernetes allows PVC/VCT divergence; `opensearch.stsStorage` intentionally keeps the existing value. No change.
- [Helm user needs `get` on PVCs in the namespace; if `lookup` is denied Helm errors rather than silently skipping] → note in docs.
- [The job needs PVC `list`/`patch`] → already granted in `templates/pre-deploy/resource-migrator-rbac.yaml`.

## Migration Plan

Additive for users: without the annotation nothing changes, including with `resourceMigration.enabled: false`. Rollback: older charts ignore the annotation; leftover annotations are harmless.

## Open Questions

- Should a chart toggle (e.g. `opensearch.pvcResizerGuard.enabled`, default `true`) be added as an escape hatch? Assumed no.
- The annotation key is hard-coded as `pvc-changed-by-job-from` (no domain prefix), as given in the request.
