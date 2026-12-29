# Tasks

## 1. Helm render guard

- [x] 1.1 Compare sizes as plain strings (storage is always given in `Gi`); no quantity-parsing helper is needed
- [x] 1.2 Add the `opensearch.pvcResizerGuard` helper: `lookup` of the PVCs by name, `fail` with `PVC <name> size after resize job is <actual> but <parameter> is <chart-size>`; call it from the PVC and StatefulSet templates of master, data and arbiter and from the snapshots and curator PVC templates, inside their existing conditions (these calls are replaced by the single call in section 4)
- [x] 1.3 Verify with `helm template` (`example.yaml`, `external.yaml`) that output is unchanged vs. `main` (diff empty) and that the guard is skipped without a cluster
- [x] 1.4 Verify the failure path against a test cluster (kind or similar) with annotated PVCs covering: mismatch fails (both directions), match passes, no annotation passes, data PVC not compared to master size (name-prefix clash), snapshots and curator PVCs compared to their own sizes, user-supplied claims skipped; confirm behavior when `lookup` is denied by RBAC
- [x] 1.5 Document the guard and the annotation in `docs/public/installation.md` (section "Persistent Volume Extension and Reduction": resizer job flow, error text, fix) and add a troubleshooting entry to `docs/public/troubleshooting.md`; verify the documented error text matches the actual `fail` message

## 2. Operator annotation cleanup

Superseded: section 5 removed this code. The ticks record the first iteration.

- [x] 2.1 Add the annotation constant and a cleanup function in `operator/controllers/opensearch_reconciler.go`: list the PVCs of the release namespace (independent of StatefulSet replicas) and merge-patch away only `pvc-changed-by-job-from`; call it at the start of `Reconcile` (removed again in section 5); verify with unit tests (`-tags unit`, fake client) for: annotation removed and other annotations kept, no patch when absent, StatefulSet with 0 replicas, snapshots and curator PVCs cleaned, patch error is returned
- [x] 2.2 Run `cd operator && make unit-test` and `go vet -tags unit ./...`; verify all pass
- [x] 2.3 Document the operator behavior (annotation removed on reconcile, no size check) in `docs/public/installation.md`; verify wording matches the spec scenarios

## 3. Integration checks

These ran against the first iteration (per-template calls, operator cleanup), as did 1.4. Cluster checks of the later
iterations are 4.6, 5.5 and 6.4.

- [x] 3.1 Build the operator image from `operator/` (Docker build runs Go unit tests) and verify it succeeds
- [x] 3.2 On a test cluster: install the chart, simulate the job (patch a PVC with `pvc-changed-by-job-from`, scale StatefulSets to 0), run `helm upgrade` with a stale size (expect render failure and no CR change), then with the correct size (expect success, annotation removed by the operator, pods back and cluster green)
- [x] 3.3 Run the `smoke` Robot suite (`robot -i smoke ./tests`) after the upgrade scenario and verify it passes; note that no Robot test can simulate the external resizer job, so 3.2 is the manual coverage for this behavior

## 4. Single check from the CR

- [x] 4.1 Save the `helm template` output of `example.yaml` and `external.yaml` from the current chart as the baseline; verify both files are written outside the repository
- [x] 4.2 Rewrite `opensearch.pvcResizerGuard` in `_helpers.tpl` to check all PVCs from the root context (conditions in design.md, Decision 2) and fail once with all mismatches; remove `opensearch.pvcResizerGuard.check`; verify with `helm lint -f example.yaml`
- [x] 4.3 Include the helper at the top of `templates/operator/cr.yaml` and remove the eight calls from the PVC and StatefulSet templates; verify a search finds exactly one include, and the output for `example.yaml` and `external.yaml` equals the baseline
- [x] 4.4 In a temporary copy of the chart with `lookup` replaced by stubbed annotated PVCs, verify the checked PVCs for: default roles, dedicated data and arbiter, snapshots on PV, on S3 and on a user claim, `existingClaim` with and without static volumes, persistence disabled and external OpenSearch; verify two mismatches give one error naming both and a matching size passes
- [x] 4.5 Update `docs/public/installation.md` and `docs/public/troubleshooting.md` (one error lists all stale PVCs; the check is run from `cr.yaml`); verify the documented text matches the `fail` message
- [x] 4.6 On a test cluster, run `helm upgrade` with two stale sizes and verify one error names both PVCs and the CR is unchanged; then run it with the correct sizes and verify it succeeds

## 5. Move the annotation cleanup to the resource migrator

- [x] 5.1 Add the cleanup step to `templates/pre-deploy/resource-migrator-job.yaml` (design.md, Decision 5); verify with `helm template` (`example.yaml`, `external.yaml`) that only the job script changes
- [x] 5.2 Run the rendered script against a stub `kubectl` (run with `gojq`, a Go version of `jq`, because `jq` is not installed on the dev machine) and verify: every annotated PVC is patched with only the annotation set to `null`; no patch when none is annotated; the step runs when no StatefulSet exists; a failing list or patch exits non-zero
- [x] 5.3 Remove `removePVCResizerAnnotation`, its call, the annotation constant and `opensearch_reconciler_pvc_annotation_test.go`; verify `operator/controllers` has no difference from the merge base with `main`, and `go test -tags unit ./...` and `go vet -tags unit ./...` pass in `operator`
- [x] 5.4 Update `docs/public/installation.md` (resizer job section, `resourceMigration.enabled` and migration job descriptions) and `docs/public/troubleshooting.md` (the job removes the annotation; manual removal when the job is disabled); verify no document still says the operator removes it
- [x] 5.5 On a test cluster, annotate a PVC and run `helm upgrade` with a stale size (expect failure, annotation kept), then with the correct size (expect the job to remove the annotation and the pods to come back)

## 6. Fail when the resource migrator is disabled

- [x] 6.1 In `opensearch.pvcResizerGuard` (`_helpers.tpl`), record whether any checked PVC is annotated and, when `.Values.resourceMigration.enabled` is false, add the error from the spec to the mismatch errors (design.md, Decision 6); update the helper comment. Verify in a temporary copy of the chart with `lookup` replaced by stubbed PVCs: disabled with matching sizes fails with one error without PVC names; disabled with a mismatch gives one failure with both errors; disabled without annotated PVCs passes; enabled behaves as before
- [x] 6.2 Verify that `helm template` output of `example.yaml` and `external.yaml` is unchanged with the job enabled, and that both still render with `resourceMigration.enabled=false`
- [x] 6.3 Update `docs/public/installation.md` (resizer job section, `resourceMigration.enabled` description, the upgrade note that suggests disabling the job) and the `docs/public/troubleshooting.md` entry (new error, enable the job, or check the sizes and remove the annotation before the upgrade); verify the documented text matches the `fail` message
- [x] 6.4 On a test cluster with an annotated PVC, run `helm upgrade` with `resourceMigration.enabled=false` (expect failure, CR and annotation unchanged), then with it enabled and the correct size (expect success and the annotation removed)
