# Tasks

## 1. Operator Role

- [x] 1.1 In `operator/charts/helm/opensearch-service/templates/operator/role.yaml`, replace the `netcracker.com` / `"*"` rule with three rules: `opensearchservices` (create, get, list, patch, update, watch, delete), `opensearchservices/status` (get, patch, update) and `opensearchservices/finalizers` (update). Verify with `helm template` (below) that the `<fullname>-service-operator` Role has exactly these three `netcracker.com` rules.
- [x] 1.2 Compare the rendered rules with `operator/controllers/opensearchservice_controller.go:75-77` and `operator/config/rbac/role.yaml` and verify that every verb of every marker is present and none is added.

## 2. Integration-tests Role

- [x] 2.1 In `operator/charts/helm/opensearch-service/templates/integration-tests/role.yaml`, remove the `netcracker.com` / `"*"` rule and keep the other rules, including the conditional `deployments/status` rule. Verify with `helm template` and `integrationTests.enabled=true` that the `<fullname>-integration-tests` Role has no `netcracker.com` rule and the other rules are unchanged.
- [x] 2.2 Grep `integration-tests/` for custom-object calls and `netcracker.com` (for example `Custom Object`, `netcracker`) and verify no test depends on the removed rule.

## 3. Installation guide

- [x] 3.1 In `docs/public/installation.md`, "Deployment Permissions" (the `netcracker.com` rule near line 270), replace `"*"` with `opensearchservices`, `opensearchservices/status` and `opensearchservices/finalizers`, keeping the same verbs. Verify that the `netcracker.com` rule has no `*` and that its verbs cover every verb of the operator Role in 1.1.

## 4. Chart verification

- [x] 4.1 Render the chart with default values plus `-f operator/charts/helm/opensearch-service/example.yaml --set opensearch.securityConfig.authc.basic.username=u,opensearch.securityConfig.authc.basic.password=p`, and verify that rendering succeeds and no `Role` or `ClusterRole` rule contains `*`. The only `'*'` left in the output is the security-plugin `index_patterns`, which is not Kubernetes RBAC.
- [x] 4.2 Render again with `integrationTests.enabled=true`, `integrationTests.statusWritingEnabled=true`, `monitoring.monitoringCoreosGroup=true`, `resourceMigration.enabled=true` and `groupMigration.enabled=true`, and verify the same result, plus that the `deployments/status` rule is present.
- [x] 4.3 Run `cd operator && make unit-test` and verify it passes. No Go code changes, so this only confirms nothing else regressed.

## 5. Cluster verification (manual)

These steps need a cluster and cannot be done locally. The user runs them.

- [ ] 5.1 Fresh install with the narrowed Roles, and verify the install succeeds and the `OpenSearchService` resource reaches a healthy status.
- [ ] 5.2 Upgrade an existing release to the narrowed Roles, and verify it succeeds. Check the operator logs for `forbidden` errors on `opensearchservices`, `opensearchservices/status` or `opensearchservices/finalizers`. A `forbidden` error means a verb or subresource is missing: add it here and in the kubebuilder markers.
- [ ] 5.3 Run the `smoke`, `backup` and `dbaas` suites (`robot -i smokeORbackupORdbaas ./tests`) and verify they pass. A `forbidden` error on `netcracker.com` in the test pod means the removed rule was needed: restore `opensearchservices` with verb `get` in `templates/integration-tests/role.yaml`.
- [ ] 5.4 With `integrationTests.statusWritingEnabled=true`, verify the status writer still patches `deployments/status` on the integration-tests Deployment.
