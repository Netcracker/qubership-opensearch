# Design

## Context

- The `netcracker.com` group has one kind, `OpenSearchService`, so `resources: ["*"]` is equivalent to `opensearchservices` plus its subresources. Subresources are not covered by the plural name, so `/status` and `/finalizers` need their own entries.
- The operator's needs are already declared in the kubebuilder markers at `operator/controllers/opensearchservice_controller.go:75-77` and mirrored in the generated `operator/config/rbac/role.yaml`. The Helm Role is hand-written, so it has drifted from those markers by using the wildcard.
- Integration tests (`integration-tests/`) use only core, `apps` and Secret keywords. The robot tests and Python helpers make no custom-object calls.- Status writing from the test pod goes to `apps/deployments/status` (`STATUS_CUSTOM_RESOURCE_*` env vars), which the conditional `deployments/status` rule already covers.
- The deployment user creates the operator Role, so Kubernetes escalation prevention requires that user to hold at least the same permissions. The installation guide's "Deployment Permissions" Role must therefore list the same resources.
- The chart renders no `ClusterRole`. The only cluster-scoped object is a `ClusterRoleBinding` to the built-in `system:auth-delegator`.

## Goals / Non-Goals

**Goals:**
- No `*` in any rendered Role or ClusterRole rule.
- Operator permissions identical to what its code uses today.

**Non-Goals:**
- Auditing or trimming other non-wildcard permissions (for example the operator's access to `secrets`).
- A new RBAC reference document.
- The `'*'` in `opensearch/security-auto-config.yaml`, which is an OpenSearch security-plugin value.
- Changing the CRD, the operator code or its kubebuilder markers.

## Decisions

1. **Operator: mirror the kubebuilder markers as three rules.** Three explicit rules (`opensearchservices`, `/status`, `/finalizers`) keep the markers and the chart Role aligned and keep the status and finalizer verbs minimal. Alternative: one rule listing all three resources with the union of verbs. Rejected because it would grant `create`, `delete` and `watch` on subresources that never use them.
2. **Integration tests: remove the `netcracker.com` rule.** The test code never touches the resource, so removal gives least privilege.
3. **Keep the integration-tests Role.** Deleting the whole Role would break the tests, because the same Role carries the `pods`, `pods/exec`, `statefulsets`, `secrets` and `deployments/status` rules. Only its `netcracker.com` rule is removed.
4. **Docs: narrow the deployment-user Role with the same verbs.** Keeping the verbs avoids a second behaviour change and satisfies escalation prevention. Subresource verbs may be narrower, but a deployer that holds the full verb set on `opensearchservices` still covers every operator rule.
5. **List `qubership.org` next to `netcracker.com`.** Added at review request to the operator Role and the installation guide, so that both stay identical. The operator code uses only `netcracker.com`. The integration-tests Role gets neither group.

## Risks / Trade-offs

- [The operator needs a verb or subresource the markers do not list] → The markers are the generated source for `config/rbac/role.yaml`; a `forbidden` error on `netcracker.com` in the operator logs during install or upgrade means a rule is missing. Add the verb or subresource and update the markers.
- [A test depends on `netcracker.com` access] → Run the `smoke`, `backup` and `dbaas` suites. If the test pod reports `forbidden` on `netcracker.com`, restore `opensearchservices` / `get` in `templates/integration-tests/role.yaml`.
- [The DBaaS credentials-reader role cannot be rendered locally] → It needs the `dbaas.netcracker.com` PhysicalDatabase API in the cluster; it already uses explicit rules, so it is not changed.

## Migration Plan

1. Merge the chart change. A normal `helm upgrade` replaces both Roles; no data migration is needed.
2. Run install and upgrade on a cluster and watch the operator logs and test pod for `forbidden` errors.
3. Rollback: revert the commit, or restore the single `netcracker.com` rule in the affected Role.
