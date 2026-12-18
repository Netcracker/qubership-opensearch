# Spec Delta

## Purpose

The opensearch-service Helm chart grants Kubernetes permissions only through explicit resource lists. Roles and the deployment-user permissions in the installation guide stay at least privilege, with no `*` wildcards.

## ADDED Requirements

### Requirement: Chart roles contain no wildcard resources

Every `Role` and `ClusterRole` that the `opensearch-service` chart renders SHALL list resources explicitly. No rule SHALL use `*` in `resources`, in `apiGroups` or in `verbs`, for any combination of chart values.

#### Scenario: Default values

- **WHEN** the chart is rendered with `helm template` using default values
- **THEN** no rendered `Role` or `ClusterRole` rule contains `*` in `apiGroups`, `resources` or `verbs`

#### Scenario: Optional components enabled

- **WHEN** the chart is rendered with `integrationTests.enabled=true`, `integrationTests.statusWritingEnabled=true`, `monitoring.monitoringCoreosGroup=true` and the migration hooks enabled
- **THEN** no rendered `Role` or `ClusterRole` rule contains `*` in `apiGroups`, `resources` or `verbs`

### Requirement: Operator role grants only the OpenSearchService permissions it uses

The operator `Role` SHALL grant access to the `netcracker.com` and `qubership.org` groups only through the following rules, which match the operator's kubebuilder RBAC markers: `opensearchservices` with create, get, list, patch, update, watch and delete; `opensearchservices/status` with get, patch and update; `opensearchservices/finalizers` with update.

#### Scenario: Operator role rules

- **WHEN** the chart is rendered
- **THEN** the `<fullname>-service-operator` Role contains exactly those three rules for `netcracker.com` and `qubership.org`, and no other rule for either group

#### Scenario: Operator keeps working after install or upgrade

- **WHEN** the chart is installed or upgraded with the narrowed Role
- **THEN** the operator reconciles the `OpenSearchService` resource and updates its status without a `forbidden` error on `netcracker.com`

### Requirement: Integration-tests role has no OpenSearchService access

The integration-tests `Role` SHALL NOT grant access to the `netcracker.com` group. Its core, `apps` and conditional `deployments/status` rules SHALL stay unchanged.

#### Scenario: Integration-tests role rules

- **WHEN** the chart is rendered with `integrationTests.enabled=true`
- **THEN** the `<fullname>-integration-tests` Role has no rule for `netcracker.com` and keeps its other rules

#### Scenario: Integration tests pass

- **WHEN** the `smoke`, `backup` and `dbaas` suites run on a cluster installed with the narrowed Role
- **THEN** the suites pass and the test pod logs no `forbidden` error on `netcracker.com`

### Requirement: Installation guide matches the narrowed permissions

The "Deployment Permissions" section of `docs/public/installation.md` SHALL list `opensearchservices`, `opensearchservices/status` and `opensearchservices/finalizers` for `netcracker.com` and `qubership.org` instead of `*`, with verbs that cover everything the operator Role grants.

#### Scenario: No wildcard in the documented deployment Role

- **WHEN** a reader checks the deployment-user Role in the "Deployment Permissions" section
- **THEN** the rules for `netcracker.com` and `qubership.org` list the three resources explicitly and does not contain `*` in `resources`

#### Scenario: Deployment user can create the operator Role

- **WHEN** a deployment user holding the documented permissions installs the chart
- **THEN** Kubernetes accepts the operator Role without an escalation error
