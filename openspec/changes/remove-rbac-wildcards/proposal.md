# Proposal

## Why

Deployment roles in production need explicit permissions. The RBAC wildcard check flags two Roles in `operator/charts/helm/opensearch-service` that grant `resources: ["*"]` under `apiGroups: netcracker.com`. The group has exactly one kind, `OpenSearchService` (plural `opensearchservices`, see `crds/crd.yaml`), so the wildcards grant more than any component needs and can be narrowed without losing access.

## What Changes

- **Operator Role** (`templates/operator/role.yaml`, Role `<fullname>-service-operator`): replace the `netcracker.com` / `*` rule with three explicit rules matching the kubebuilder markers at `operator/controllers/opensearchservice_controller.go:75-77` and `operator/config/rbac/role.yaml`:
  - `opensearchservices`: create, get, list, patch, update, watch, delete
  - `opensearchservices/status`: get, patch, update
  - `opensearchservices/finalizers`: update
- **Integration-tests Role** (`templates/integration-tests/role.yaml`, Role `<fullname>-integration-tests`): remove the `netcracker.com` / `*` rule (verb `get`). Nothing in `integration-tests/` calls a `netcracker.com` custom resource, and every other rule in the Role is still required, so the Role itself stays.
- **Installation guide** (`docs/public/installation.md`, "Deployment Permissions"): replace `resources: ["*"]` for `netcracker.com` in the deployment user's Role with `opensearchservices`, `opensearchservices/status` and `opensearchservices/finalizers`, keeping the same verbs. Escalation prevention requires the deployer to hold every permission that the operator Role it creates grants.
- **`qubership.org` group:** the three operator rules and the matching rules in the installation guide list `qubership.org` next to `netcracker.com`, as requested in review. The operator code uses only `netcracker.com`.
- No new Helm values, no CRD or API change, no change to rendered resources other than the two Roles.

## Capabilities

### New Capabilities
- `rbac-least-privilege`: the Roles and ClusterRoles that the chart renders, and the deployment-user permissions documented in the installation guide, grant only explicit resources, with no `*` wildcards.

### Modified Capabilities

None. `openspec/specs/` is empty, so there is no existing capability to modify.

## Impact

- Files: `operator/charts/helm/opensearch-service/templates/operator/role.yaml`, `operator/charts/helm/opensearch-service/templates/integration-tests/role.yaml`, `docs/public/installation.md`.
- Backward compatibility: the operator keeps every permission it uses today (the markers list all of them), so install and upgrade behaviour is unchanged. The integration-tests pod loses a `get` on `netcracker.com` resources that no test uses.
- Risk: a missing verb or subresource shows up as a `forbidden` error on `netcracker.com` in the operator logs or the test pod. Install, upgrade and the integration tests (`smoke`, `backup`, `dbaas`) must be run on a cluster; this cannot be verified locally.
- Out of scope: the `'*'` in `opensearch/security-auto-config.yaml` is an OpenSearch security-plugin `index_patterns` value, not Kubernetes RBAC. A separate RBAC reference document is not part of this change.
