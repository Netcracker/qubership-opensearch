# Tasks

## 1. Helm render guard

- [x] 1.1 Compare sizes as plain strings (storage is always given in `Gi`); no quantity-parsing helper is needed
- [x] 1.2 Add per-role `opensearch.pvcResizerGuard` helper (args: StatefulSet name, chart size): `lookup` of PVCs, regex `^pvc-<sts>-[0-9]+$`, `fail` with `PVC <name> size after resize job is <actual> but <parameter> is <chart-size>`; call it from `master|data|arbiter-pvc.yaml` and `master|data|arbiter-sts.yaml` inside their existing enabled/persistence conditions (so external OpenSearch, disabled persistence and `existingClaim` are skipped); also call it, with the exact PVC name, from `snapshots-pvc.yaml` (`opensearch.snapshots.size`) and `curator/curator-pvc.yaml` (`curator.storage.size`), using the same `default "1Gi"` as those templates and skipping user-supplied claims; verify each of the eight templates triggers the failure when its PVC has a mismatching annotation
- [x] 1.3 Verify with `helm template` (`example.yaml`, `external.yaml`) that output is unchanged vs. `main` (diff empty) and that the guard is skipped without a cluster
- [x] 1.4 Verify the failure path against a test cluster (kind or similar) with annotated PVCs covering: mismatch fails (both directions), match passes, no annotation passes, data PVC not compared to master size (name-prefix clash), snapshots and curator PVCs compared to their own sizes, user-supplied claims skipped; confirm behavior when `lookup` is denied by RBAC
- [x] 1.5 Document the guard and the annotation in `docs/public/installation.md` (section "Persistent Volume Extension and Reduction": resizer job flow, error text, fix) and add a troubleshooting entry to `docs/public/troubleshooting.md`; verify the documented error text matches the actual `fail` message

## 2. Operator annotation cleanup

- [x] 2.1 Add the annotation constant and a cleanup function in `operator/controllers/opensearch_reconciler.go`: for each StatefulSet in `statefulSetNames`, list PVCs matching `^pvc-<sts>-\d+$` (independent of replicas), plus the snapshots PVC (`pvc-<OpenSearch name>-snapshots`) and curator PVC (`pvc-<spec.curator.name>`), and merge-patch away only `pvc-changed-by-job-from`; call it at the start of `Reconcile`; verify with unit tests (`-tags unit`, fake client) for: annotation removed and other annotations kept, no patch when absent, StatefulSet with 0 replicas, snapshots and curator PVCs cleaned (and a missing one ignored), another application's PVC untouched, name-prefix clash (`opensearch` vs `opensearch-data`), patch error is returned
- [x] 2.2 Run `cd operator && make unit-test` and `go vet -tags unit ./...`; verify all pass
- [x] 2.3 Document the operator behavior (annotation removed on reconcile, no size check) in `docs/public/installation.md` and `docs/internal/operator-guide.md`; verify wording matches the spec scenarios

## 3. Integration checks

- [x] 3.1 Build the operator image from `operator/` (Docker build runs Go unit tests) and verify it succeeds
- [x] 3.2 On a test cluster: install the chart, simulate the job (patch a PVC with `pvc-changed-by-job-from`, scale StatefulSets to 0), run `helm upgrade` with a stale size (expect render failure and no CR change), then with the correct size (expect success, annotation removed by the operator, pods back and cluster green)
- [x] 3.3 Run the `smoke` Robot suite (`robot -i smoke ./tests`) after the upgrade scenario and verify it passes; note that no Robot test can simulate the external resizer job, so 3.2 is the manual coverage for this behavior
