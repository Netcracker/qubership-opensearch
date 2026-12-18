# Design

## Context

See proposal.md for motivation. Observed current state:

- **Chart sizes**: master/data/arbiter sizes come from `opensearch.<role>.persistence.size`. Data and arbiter StatefulSets (`data-sts.yaml`, `arbiter-sts.yaml`) put it straight into `volumeClaimTemplates`; the master StatefulSet uses `opensearch.stsStorage` (`_helpers.tpl`), which `lookup`s the existing StatefulSet because `volumeClaimTemplates` is immutable. `master-pvc.yaml`/`data-pvc.yaml`/`arbiter-pvc.yaml` render static-PV PVCs named `pvc-<sts>-<index>`.
- **Operator**: `OpenSearchReconciler.Reconcile` (`opensearch_reconciler.go`) calls `reconcileOpenSearchPVCSize` → `resizeOpenSearchReplicaPVC` for the **master** StatefulSet only. It iterates `ordinal := replicas-1 … 0` (so a StatefulSet at 0 replicas is skipped), expands the PVC when `desired > current`, and errors with "PVC shrinking is forbidden" when `desired < current`. PVC name is `pvc-<sts>-<ordinal>`. `statefulSetNames` in the CR lists all OpenSearch StatefulSets. The operator role already has `get/list/patch` on PVCs.
- `lookup` is a Helm feature already used in the chart (`opensearch.stsStorage`, `opensearch.currentVersion`); it returns empty without a cluster.

## Goals / Non-Goals

**Goals:**
- Fail fast, at render time, when a resizer-changed PVC disagrees with the chart value, so a stale value never reaches the CR or the operator.
- Remove the marker annotation from the PVCs via the operator.
- Stay backward compatible: no behavior change without the annotation; no CRD/API change.

**Non-Goals:**
- Implementing or invoking the PVC resizer job, or restoring StatefulSet/Deployment replicas.
- Any size check or guard in the operator, and any change to its existing expansion/shrink logic (the Helm guard is the single gate).
- Validating the annotation value (previous size) beyond showing it in the error message.
- A values toggle to disable the guard (see Open Questions).

## Decisions

**1. Helm guard as a dedicated check template using `lookup` of all PVCs in the namespace.**
New per-role helper `opensearch.pvcResizerGuard` (in `_helpers.tpl`), called with the role's StatefulSet name and chart size (`master-nodes` + `opensearch.master.persistence.size`, `<fullname>-data`, `<fullname>-arbiter`). It does `lookup "v1" "PersistentVolumeClaim" .Release.Namespace ""` and selects PVCs whose name matches `^pvc-<quotemeta sts>-[0-9]+$`.
The helper is called from **each role's PVC template and StatefulSet template** (`master|data|arbiter-pvc.yaml` and `master|data|arbiter-sts.yaml`), inside the existing enabled/persistence conditions, so every install mode is covered: the PVC templates render only for static `persistentVolumes`, the StatefulSet templates for `volumeClaimTemplates` installs. A render that includes both runs the check twice (cheap, same result). No new template file.
Two further PVCs are not StatefulSet claims and have fixed names: the **snapshots** PVC (`pvc-<fullname>-snapshots`, size `opensearch.snapshots.size`, created by `snapshots-pvc.yaml`) and the **curator** PVC (`pvc-<fullname>-curator`, size `curator.storage.size`, created by `curator/curator-pvc.yaml`). The helper therefore takes either a name regex or an exact name; both templates call it inside their existing conditions, so user-supplied claims (`persistentVolumeClaim` set) are skipped because the chart neither creates them nor owns their size. Both templates default the size to `1Gi` when unset — the guard must compare against that same defaulted value, not the raw empty value.
*Why*: independent of replica count (job leaves 0) and of the PV list; the digits-only anchor avoids master/data prefix clashes (`pvc-opensearch-` vs `pvc-opensearch-data-0`) and skips `*-snapshots`; the check sits next to where each size is rendered. *Alternatives*: a dedicated render-only template file — rejected (extra file, unconditional, not tied to a role); per-ordinal `lookup` by name — rejected, depends on replicas and does N lookups.

**2. Plain string comparison of sizes.**
The PVC's `spec.resources.requests.storage` is compared with the chart value as strings (`ne $actual (toString $size)`). Storage sizes are always given in `Gi`, so no quantity parsing is needed. *Alternative*: a quantity-to-bytes helper so `5Gi` equals `5120Mi` — rejected as unnecessary complexity.

**3. Short fail message.** `PVC <name> size after resize job is <actual> but <parameter> is <chart-size>`. It names the PVC, the actual request, the chart parameter and its value; the user sets the parameter to the actual size and re-runs.

**4. Operator only removes the annotation, unconditionally.**
Add a cleanup step at the start of `OpenSearchReconciler.Reconcile`: for each StatefulSet in `statefulSetNames`, list PVCs in the namespace (`client.List`, filter by `^pvc-<sts>-\d+$`), and for every PVC that has the annotation issue a merge patch that removes only that annotation key. The same step also targets the two fixed-name PVCs: snapshots (`pvc-<OpenSearch name>-snapshots`) and curator (`pvc-<spec.curator.name>`, which the CR already carries as `<fullname>-curator`); a missing PVC (NotFound) is ignored. No size comparison, no change to the existing resize code. The operator never touches PVCs outside this set, so other applications' PVCs in the namespace stay untouched. The OpenSearch fullname the operator uses for the snapshots PVC name must be confirmed during implementation (it should match the chart's `opensearch.fullname`; `OPENSEARCH_NAME` env is the likely source). *Why*: the Helm guard is the gate — a mismatching release never renders, so the operator is never driven with a stale size; duplicating the check would add code and a second source of truth. Listing by name instead of ordinals loop is needed because the job leaves replicas at 0 and the existing loop (`replicas-1`) would never reach the PVCs. *Alternative*: hook into `resizeOpenSearchReplicaPVC` — rejected, master-only and skipped at 0 replicas.

## Risks / Trade-offs

- [`lookup` returns nothing in `helm template`/`--dry-run`/ArgoCD-style plain render] → the guard is effective only on real `helm upgrade/install`. Documented.
- [Operator removes the annotation on any reconcile, not only the one triggered by the corrected `helm upgrade`. If it reconciles between the job finishing and the user's `helm upgrade` (operator restart, resync, other CR change), the annotation is gone and the Helm guard no longer protects that upgrade] → Inherent to "operator just deletes it". Reduce the window by running the Helm upgrade right after the job; see Open Questions for a stricter trigger.
- [String comparison treats equal quantities in different notation (`5Gi` vs `5120Mi`) as different] → sizes are always given in `Gi`, so this is accepted.
- [Master `volumeClaimTemplates` still holds the old size after the job] → Kubernetes allows PVC/VCT divergence; `opensearch.stsStorage` intentionally keeps the existing value. No change.
- [Helm user needs `list` on PVCs in the namespace; if `lookup` is denied Helm errors rather than silently skipping] → verify during implementation and note in docs.
- [Operator role needs PVC `list`/`patch`] → already granted in `templates/operator/role.yaml`.

## Migration Plan

Additive. Upgrade chart and operator together; without the annotation nothing changes. Rollback: older chart/operator ignore the annotation; leftover annotations are harmless.

## Open Questions

- Should the cleanup be limited to reconciles triggered by a CR/spec change (i.e. a Helm upgrade) rather than every reconcile, to close the window described in Risks? Assumed no (simplest: always delete); this does not change the specs.
- Should a chart toggle (e.g. `opensearch.pvcResizerGuard.enabled`, default `true`) be added as an escape hatch? Assumed no.
- The annotation key is hard-coded as `pvc-changed-by-job-from` (no domain prefix), as given in the request.
