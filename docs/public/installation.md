This chapter describes the installation and configuration procedures of OpenSearch.

<!-- #GFCFilterMarkerStart# -->
The following topics are covered in this chapter:

<!-- TOC -->
* [Deployment Structure](#deployment-structure)
  * [Deployment Units](#deployment-units)
  * [Main app: opensearch-service](#main-app-opensearch-service)
  * [CRD app: opensearch-crd](#crd-app-opensearch-crd)
  * [Installation and Upgrade Order](#installation-and-upgrade-order)
* [Prerequisites](#prerequisites)
  * [Common](#common)
    * [Custom Resource Definitions](#custom-resource-definitions)
    * [Deployment Permissions](#deployment-permissions)
    * [Multiple Availability Zone](#multiple-availability-zone)
    * [Storage Types](#storage-types)
      * [Dynamic Persistent Volume Provisioning](#dynamic-persistent-volume-provisioning)
      * [Predefined Persistent Volumes](#predefined-persistent-volumes)
      * [Persistent Volume Extension and Reduction](#persistent-volume-extension-and-reduction)
    * [Installation Modes](#installation-modes)
      * [Joint](#joint)
      * [Separate](#separate)
      * [Deployment With Arbiter Node](#deployment-with-arbiter-node)
  * [Kubernetes](#kubernetes)
  * [OpenShift](#openshift)
  * [Google Cloud](#google-cloud)
  * [AWS](#aws)
* [Best Practices and Recommendations](#best-practices-and-recommendations)
  * [OpenSearch Configurations](#opensearch-configurations)
    * [Automatic Index Creation](#automatic-index-creation)
  * [Index Configurations](#index-configurations)
    * [Global Index Settings by Pattern](#global-index-settings-by-pattern)
    * [Number of Shards](#number-of-shards)
    * [Index Templates](#index-templates)
  * [HWE](#hwe)
    * [Small](#small)
    * [Medium](#medium)
    * [Large](#large)
* [Configure OpenSearch and Dashboards](#configure-opensearch-and-dashboards)
  * [Configure OpenSearch](#configure-opensearch)
    * [OpenSearch Properties](#opensearch-properties)
    * [Logging and JVM](#logging-and-jvm)
    * [Index Settings](#index-settings)
    * [What Not to Do](#what-not-to-do)
  * [Configure OpenSearch Dashboards](#configure-opensearch-dashboards)
    * [Dashboards Properties](#dashboards-properties)
    * [What Not to Do](#what-not-to-do-1)
* [Parameters](#parameters)
  * [Cloud Integration Parameters](#cloud-integration-parameters)
  * [Global](#global)
    * [Disaster Recovery](#disaster-recovery)
  * [Dashboards](#dashboards)
  * [Operator](#operator)
  * [OpenSearch](#opensearch)
    * [Master Nodes](#master-nodes)
    * [Arbiter Nodes](#arbiter-nodes)
    * [Data Nodes](#data-nodes)
    * [Client Nodes](#client-nodes)
    * [Snapshots](#snapshots)
  * [Pod Scheduler](#pod-scheduler)
  * [Monitoring](#monitoring)
  * [OpenSearch DBaaS Adapter](#opensearch-dbaas-adapter)
  * [Curator](#curator)
  * [Status Provisioner](#status-provisioner)
  * [Update Resources](#update-resources)
  * [Resource Migration](#resource-migration)
  * [Group Migration](#group-migration)
  * [Migration](#migration)
  * [Integration Tests](#integration-tests)
    * [Tags Description](#tags-description)
* [Installation](#installation)
  * [Before You Begin](#before-you-begin)
    * [Helm](#helm)
  * [On-Prem Examples](#on-prem-examples)
    * [HA Scheme](#ha-scheme)
    * [DR Scheme](#dr-scheme)
  * [Google Cloud Examples](#google-cloud-examples)
    * [HA Scheme](#ha-scheme-1)
    * [DR Scheme](#dr-scheme-1)
  * [AWS Examples](#aws-examples)
    * [HA Scheme](#ha-scheme-2)
    * [DR Scheme](#dr-scheme-2)
  * [Azure Examples](#azure-examples)
    * [HA Scheme](#ha-scheme-3)
    * [DR Scheme](#dr-scheme-3)
* [Upgrade](#upgrade)
  * [Common](#common-1)
  * [Scale-In Cluster](#scale-in-cluster)
  * [Rolling Upgrade](#rolling-upgrade)
    * [Operator rolling upgrade feature](#operator-rolling-upgrade-feature)
      * [Algorithm description](#algorithm-description)
        * [Preparation](#preparation)
        * [Rolling Upgrade procedure](#rolling-upgrade-procedure)
  * [CRD Upgrade](#crd-upgrade)
    * [Automatic CRD Upgrade](#automatic-crd-upgrade)
  * [Migration](#migration-1)
    * [Migration to OpenSearch 3.x (OpenSearch Service 2.x.x)](#migration-to-opensearch-3x-opensearch-service-2xx)
    * [OpenSearch Dashboards](#opensearch-dashboards)
    * [Migration to OpenSearch 2.x (OpenSearch Service 1.x.x)](#migration-to-opensearch-2x-opensearch-service-1xx)
    * [Resource Migration](#resource-migration-1)
    * [Migration From OpenDistro Elasticsearch](#migration-from-opendistro-elasticsearch)
      * [Manual Migration Steps](#manual-migration-steps)
      * [Backup and Restore](#backup-and-restore)
      * [Migrate From Elasticsearch 6.8 Service](#migrate-from-elasticsearch-68-service)
        * [Migrate Elasticsearch 6.8 Persistent Volumes](#migrate-elasticsearch-68-persistent-volumes)
        * [Manual Migration From Elasticsearch 6.8](#manual-migration-from-elasticsearch-68)
    * [Declarative Physical Database Registration](#declarative-physical-database-registration)
    * [DBaaS Adapter Migration](#dbaas-adapter-migration)
  * [Rollback](#rollback)
* [Additional Features](#additional-features)
  * [Multiple Availability Zone Deployment](#multiple-availability-zone-deployment)
    * [Affinity](#affinity)
      * [Replicas Fewer Than Availability Zones](#replicas-fewer-than-availability-zones)
      * [Replicas More Than Availability Zones](#replicas-more-than-availability-zones)
<!-- TOC -->
<!-- #GFCFilterMarkerEnd# -->

# Deployment Structure

OpenSearch is delivered as two **applications** (deployment units): one carries the Custom Resource Definition,
one carries the workload. Each application is built, versioned and promoted separately by the CI pipeline,
and is installed separately — with its own set of deployment parameters and its own set of rights required from the deployment user.

## Deployment Units

OpenSearch is delivered with the following applications:

- Main app: `opensearch-service`
- CRD app: `opensearch-crd`

| Application          | Type     | Contents                                                                                                                              | Custom resource     | Service account           | Deploy user rights                        |
|----------------------|----------|---------------------------------------------------------------------------------------------------------------------------------------|---------------------|---------------------------|-------------------------------------------|
| `opensearch-service` | Main app | OpenSearch operator, OpenSearch nodes, OpenSearch Dashboards, the supplementary services listed below, and the `OpenSearchService` CR | `OpenSearchService` | `<name>-service-operator` | Namespace `admin` / project-level Role    |
| `opensearch-crd`     | CRD app  | `OpenSearchService` CRD (`opensearchservices.netcracker.com`)                                                                         | n/a                 | n/a                       | Cluster administrator (CRD create/update) |

Definitions of the deployment unit types:

- **Main app** — the primary deployment unit of the product. It installs the operator and the product's own workloads
  (OpenSearch pods, services, secrets, config maps, PVCs) into a single namespace. This is the unit you redeploy when
  you change OpenSearch configuration. OpenSearch keeps the core cluster and the supplementary services in a single main
  application: they are installed, upgraded and scaled together in one namespace.
- **CRD app** — a deployment unit that contains only the Custom Resource Definitions of the main app. CRDs are
  cluster-scoped objects, so creating or updating them requires cluster administrator rights that a namespace-level
  deployment user normally does not have. Splitting the CRDs into their own application lets the cluster
  administrator install and upgrade them independently of (and before) the namespace deployments that consume them.
  The CRD app installs nothing into the product namespace.

**Note**: The main app ships its CRD in the `crds/` folder of the chart, so a plain `helm install`/`helm upgrade`
creates the `OpenSearchService` CRD together with the rest of the release. In environments where the deployment user
has no cluster-wide rights, the CRD is not created by Helm — it is installed by the `opensearch-crd`
application, or applied out-of-band by a cluster administrator. See
[Custom Resource Definitions](#custom-resource-definitions), [Deployment Permissions](#deployment-permissions),
[CRD Upgrade](#crd-upgrade) and [Automatic CRD Upgrade](#automatic-crd-upgrade).

## Main app: opensearch-service

The `opensearch-service` application installs the OpenSearch cluster and the operator that manages it. It consists
of the following components:

| Component                     | Deployment parameter | Purpose                                                                                                                                                                                                                                                                                                                     |
|-------------------------------|----------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `OpenSearch Service operator` | always installed     | Kubernetes operator that reconciles the `OpenSearchService` custom resource: manages the node pods, services, secrets and config maps, performs rolling updates, applies index settings and manages Disaster Recovery replication.                                                                                          |
| `OpenSearch master nodes`     | `opensearch.master`  | The cluster manager nodes that hold the cluster metadata. In [joint](#joint) mode they also serve index data.                                                                                                                                                                                                               |
| `OpenSearch data nodes`       | `opensearch.data`    | The nodes that store and serve index data.                                                                                                                                                                                                                                                                                  |
| `OpenSearch client nodes`     | `opensearch.client`  | The edge nodes that accept client REST and transport traffic.                                                                                                                                                                                                                                                               |
| `OpenSearch arbiter nodes`    | `opensearch.arbiter` | Optional cluster manager vote nodes that stabilize the cluster if the `master` nodes go down; they are installed on Kubernetes nodes different from the `master` nodes.                                                                                                                                                     |
| `tls-init` job                | `global.tls`         | Pre-deploy job (Helm `pre-install`/`pre-upgrade` hook) that generates the development TLS certificates when `global.tls.generateCerts` is enabled and `cert-manager` is not used.                                                                                                                                           |
| Pre-deploy migration jobs     |                      | Pre-deploy hook jobs that prepare an existing cluster before the new release: the owner-reference migrator (`groupMigration.enabled`), the resource migrator that syncs the StatefulSet PVC annotations on upgrade and removes the PVC resizer job annotation (`resourceMigration.enabled`) and the 1.x indices migrator for the upgrade to 3.x (`migration.enabled`). |

In addition to the core components, the same application ships the following supplementary services. Each one has its
own `enabled` flag, so a deployment enables only the services it needs:

| Service                  | Deployment parameter      | Purpose                                                                                                                                                                                                                                              | `enabled` default |
|--------------------------|---------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------|
| OpenSearch Dashboards    | `dashboards`              | Web UI for browsing indices, searching documents and monitoring the cluster. Exposed through Ingress or Gateway API `HTTPRoute`.                                                                                                                     | `false`           |
| Monitoring               | `monitoring`              | Collects OpenSearch metrics and ships them to the monitoring stack. Ships the Grafana dashboards and Prometheus rules.                                                                                                                               | `false`           |
| Pod Scheduler            | `podScheduler`            | Custom Kubernetes pod scheduler that assigns OpenSearch pods to the nodes that hold their `hostPath` persistent volumes. Required when `persistentVolumes` and `nodes` are specified for `master` or `data` persistence.                             | `true`            |
| OpenSearch DBaaS Adapter | `dbaasAdapter`            | Connects DBaaS-managed applications to OpenSearch with per-index credentials and the necessary grants.                                                                                                                                               | `false`           |
| Curator                  | `curator`                 | Creates snapshots on a schedule and removes old snapshots according to the retention policies.                                                                                                                                                       | `false`           |
| Indices Cleaner          | `curator`                 | Removes old indices according to the retention policies.                                                                                                                                                                                             | `false`           |
| Status Provisioner       | `statusProvisioner`       | Waits for the OpenSearch cluster to become ready and publishes the deployment status to the deployment tooling. It must stay enabled when the service is delivered by a App Deployer job — disabling it makes the deployment job fail.               | `true`            |
| Integration tests        | `integrationTests`        | Integration test suite executed during installation or upgrade to verify the deployment.                                                                                                                                                             | `false`           |
| Disaster Recovery        | `global.disasterRecovery` | Setting the mode to `active` or `standby` enables cross-cluster replication between the sites and the `SiteManager` custom resource for DR switchover; the Replication Watcher can additionally check that the `standby` replication runs correctly. | `false`           |

**Note**: The `enabled` column lists the defaults of the `opensearch-service` chart. In cloud environments the
deployment tooling resolves the flags from the cloud parameters, which may override the chart defaults — for example,
the `MONITORING_ENABLED` cloud parameter is `true` by default, so monitoring is enabled by default in the cloud even
though the chart default of `monitoring.enabled` is `false`.

For the deployment parameters of each service, see the [Parameters](#parameters) section.

## CRD app: opensearch-crd

Installs the `OpenSearchService` CRD (`opensearchservices.netcracker.com`) only. Deploying it has no effect in the
product namespace.

## Installation and Upgrade Order

Install and upgrade the applications in this order:

1. `opensearch-crd` — the `OpenSearchService` CRD must be in place before the main app. The other CRDs listed
   in [Custom Resource Definitions](#custom-resource-definitions) are provided by their own products (the monitoring
   stack, Site Manager) and are installed by them. See [CRD Upgrade](#crd-upgrade).
2. `opensearch-service` — wait for all nodes to be ready before you continue:

    ```bash
    kubectl -n <namespace> get pods --selector role in (master,data,client,arbiter)
    ```

    All node pods — `opensearch.master.replicas` master nodes, `opensearch.data.replicas` data nodes and
    `opensearch.client.replicas` client nodes — should be `Running` and `1/1 Ready`.

The CRD and the application that uses it must be the same version. A version mismatch makes the operator send a CR
that the installed schema rejects, which surfaces as CR apply and validation errors.

Two deviations from this order are supported:

- For an externally managed OpenSearch, the nodes are not installed at all. Set `global.externalOpensearch.enabled` to
  `true` together with `global.externalOpensearch.url`, `username` and `password`, and the chart installs the operator,
  Dashboards and the supplementary services against the existing cluster. See the [Global](#global) parameters.
- In environments without cluster-wide permissions, the CRD is created out-of-band by a cluster administrator instead
  of by the CRD app. See [Custom Resource Definitions](#custom-resource-definitions).

To change OpenSearch or OpenSearch Dashboards configuration of an installed cluster, see
[Configure OpenSearch and Dashboards](#configure-opensearch-and-dashboards).

# Prerequisites

## Common

Before you start the installation and configuration of an OpenSearch cluster, ensure the following requirements are met:

* Kubernetes 1.21+ or OpenShift 4.10+
* `kubectl` 1.21+ or `oc` 4.10+ CLI
* Helm 3.0+
* All required CRDs are installed
  
Note the following terms:

* `DEPLOY_W_HELM` means installation is performed with `helm install/upgrade` commands, not `helm template + kubectl apply`.

### Custom Resource Definitions

The following Custom Resource Definitions should be installed to the cloud before the installation of OpenSearch:

* `OpenSearchService` - When you deploy with restricted rights or the CRDs' creation is disabled by the Deployer job. For more information, see [Automatic CRD Upgrade](#automatic-crd-upgrade).
* `GrafanaDashboard`, `PrometheusRule`, and `ServiceMonitor` - They should be installed when you deploy OpenSearch monitoring with `monitoring.enabled=true`.
   You need to install the Monitoring Operator service before the OpenSearch installation.
* `SiteManager` - It is installed when you deploy OpenSearch with Disaster Recovery support (`global.disasterRecovery.mode`). You have to install the SiteManager service before the OpenSearch
   installation.

**Important**: To create CRDs, you must have cloud rights for `CustomResourceDefinitions`.
If the deployment user does not have the necessary rights, you need to perform the steps described in the [Deployment Permissions](#deployment-permissions) section before the installation.

**Note**: If you deploy OpenSearch service to Kubernetes version less than 1.16, you have to manually install CRD from `config/crd/old/netcracker.com_opensearchservices.yaml`
and disable automatic CRD creation by Helm in the following way:

### Deployment Permissions

To avoid using `cluster-wide` rights during the deployment, the following conditions are required:

* The cloud administrator creates the namespace/project in advance.
* The following grants should be provided for the `Role` of the deployment user:

    <details>
    <summary>Click to expand YAML</summary>

    ```yaml
    rules:
      - apiGroups:
          - netcracker.com
        resources:
          - "*"
        verbs:
          - create
          - get
          - list
          - patch
          - update
          - watch
          - delete
      - apiGroups:
          - ""
        resources:
          - pods
          - services
          - endpoints
          - persistentvolumeclaims
          - configmaps
          - secrets
          - pods/exec
          - pods/portforward
          - pods/attach
          - pods/binding
          - serviceaccounts
        verbs:
          - create
          - get
          - list
          - patch
          - update
          - watch
          - delete
      - apiGroups:
          - apps
        resources:
          - deployments
          - deployments/scale
          - deployments/status
        verbs:
          - create
          - get
          - list
          - patch
          - update
          - watch
          - delete
          - deletecollection
      - apiGroups:
          - batch
        resources:
          - jobs
          - jobs/status
        verbs:
          - create
          - get
          - list
          - patch
          - update
          - watch
          - delete
      - apiGroups:
          - ""
        resources:
          - events
        verbs:
          - create
      - apiGroups:
          - apps
        resources:
          - statefulsets
          - statefulsets/scale
          - statefulsets/status
        verbs:
          - create
          - delete
          - get
          - list
          - patch
          - update
          - watch
      - apiGroups:
          - networking.k8s.io
        resources:
          - ingresses
        verbs:
          - create
          - delete
          - get
          - list
          - patch
          - update
      - apiGroups:
          - rbac.authorization.k8s.io
        resources:
          - roles
          - rolebindings
        verbs:
          - create
          - delete
          - get
          - list
          - patch
          - update
      - apiGroups:
          - integreatly.org
        resources:
          - grafanadashboards
        verbs:
          - create
          - delete
          - get
          - list
          - patch
          - update
      - apiGroups:
          - monitoring.coreos.com
        resources:
          - servicemonitors
          - prometheusrules
        verbs:
          - create
          - delete
          - get
          - list
          - patch
          - update
      - apiGroups:
          - policy
        resources:
          - poddisruptionbudgets
        verbs:
          - create
          - get
          - patch
      - apiGroups:
          - cert-manager.io
        resources:
          - certificates
        verbs:
          - create
          - get
          - patch
    ```

    </details>

The following rules require `cluster-wide` permissions. If it is not possible to provide them to the deployment user, you have to apply the resources manually.

* If OpenSearch is installed in the disaster recovery mode and authentication on the disaster recovery server is enabled, cluster role binding for the `system:auth-delegator` role must be created.

  ```yaml
  kind: ClusterRoleBinding
  apiVersion: rbac.authorization.k8s.io/v1
  metadata:
    name: token-review-crb-NAMESPACE
  subjects:
    - kind: ServiceAccount
      name: opensearch-service-operator
      namespace: NAMESPACE
  roleRef:
    apiGroup: rbac.authorization.k8s.io
    kind: ClusterRole
    name: system:auth-delegator
  ```

* To avoid applying the CRD manually, the following grants should be provided for `ClusterRole` of the deployment user:

  ```yaml
      rules:
        - apiGroups: ["apiextensions.k8s.io"]
          resources: ["customresourcedefinitions"]
          verbs: ["get", "create", "patch"]
    ```

* The custom resource definition `OpenSearchService` should be created/applied before the installation if the corresponding rights cannot be provided to the deployment user.

    <!-- #GFCFilterMarkerStart# -->  
  The CRD for this version is stored in [crd.yaml](/operator/charts/helm/opensearch-service/crds/crd.yaml) file and can be
  applied with the following command:

    ```sh
    kubectl replace -f crd.yaml
    ```

    <!-- #GFCFilterMarkerEnd# -->

* To run `privileged` containers or actions on Kubernetes before 1.25 version, apply `PodSecurityPolicy` from [psp.yaml](/operator/charts/helm/opensearch-service/templates/psp.yaml),
  create `ClusterRole` with its usage, and bind it to `ServiceAccount` with `$OPENSEARCH_FULLNAME` name using `ClusterRoleBinding`.

* To run `privileged` containers or actions on Kubernetes 1.25+ version, provide the `privileged` policy to the OpenSearch namespace. It can be performed with the following command:

  ```bash
  kubectl label --overwrite ns "$OPENSEARCH_NAMESPACE" pod-security.kubernetes.io/enforce=privileged
  ```

  This command can be executed automatically with the `ENABLE_PRIVILEGED_PSS: true` property in the deployment parameters. It requires the following cluster rights for the deployment user:

  ```yaml
    - apiGroups: [""]
      resources: ["namespaces"]
      verbs: ["patch"]
      resourceNames:
      - $OPENSEARCH_NAMESPACE
  ```

* The `global.psp.create` parameter should be defined as "false".

### Multiple Availability Zone

If Kubernetes cluster has several availability zones, it is more reliable to start OpenSearch pods in different availability zones.
For more information, refer to [Multiple Availability Zone Deployment](#multiple-availability-zone-deployment).

### Storage Types

The following are a few approaches of storage management used in the OpenSearch service solution deployment:

* Dynamic Persistent Volume Provisioning
* Predefined Persistent Volumes

#### Dynamic Persistent Volume Provisioning

OpenSearch Helm installation supports specifying storage class for master, arbiter, and data Persistent Volume Claims.
If you are setting up the persistent volumes' resource in Kubernetes, map the OpenSearch pods to the volume using
the `opensearch.master.persistence.storageClass`, `opensearch.arbiter.persistence.storageClass`, or `opensearch.data.persistence.storageClass` parameter.

#### Predefined Persistent Volumes

If you have prepared Persistent Volumes without storage class and dynamic provisioning, you can specify Persistent Volumes names using
the `opensearch.master.persistence.persistentVolumes`, `opensearch.arbiter.persistence.persistentVolumes`, or `opensearch.data.persistence.persistentVolumes` parameter.

For example:

```yaml
opensearch:
  master:
    persistence:
      persistentVolumes:
        - pv-opensearch-master-1
        - pv-opensearch-master-2
        - pv-opensearch-master-3
```

Persistent Volumes should be created on the corresponding Kubernetes nodes and should be in the `Available` state.

Set the appropriate UID and GID on hostPath directories and rule for SELinux:

```sh
chown -R 1000:1000 /mnt/data/<pv-name>
```

You also need to specify node names through `opensearch.master.persistence.nodes`, `opensearch.arbiter.persistence.nodes`, or `opensearch.data.persistence.nodes` parameter in the same order
in which the Persistent Volumes are specified so that OpenSearch pods are assigned to these nodes.

#### Persistent Volume Extension and Reduction

**Applicability**: PVC size extension is applicable only for the **joint** installation scheme, where master and data roles are on the same nodes.
In the **separate** scheme (where master and data nodes use different StatefulSets and PVCs), the procedures in this section apply to the master PVCs used for cluster metadata;
Data node PVC expansion depends on your storage class and platform.

**Persistent Volume extension**

You can increase the size of a Persistent Volume Claim (PVC) when the underlying StorageClass supports volume expansion.
Ensure the StorageClass has `allowVolumeExpansion: true`. Then:

1. Update the size in your Helm values (for example, `opensearch.master.persistence.size`) to the desired larger value.
2. Upgrade the release so the operator requests the new PVC size.
3. When a volume reports a pending resize, the operator holds that OpenSearch pod down, then brings it back.
The pod must become Ready and the cluster must be green before the next pod is held. The PVC itself is not recreated.

**Persistent Volume reduction is not supported**

Reducing the size of an existing PVC (or the underlying Persistent Volume) is **not supported** by Kubernetes and by most storage providers.
Once a volume is created or expanded, you cannot shrink it.
Attempting to reduce the requested size in the PVC spec can lead to failed state or undefined behavior.

**How to fix if you tried to do storage reduction**

If you have already changed the Helm values (or the PVC spec) to a smaller size in an attempt to reduce storage:

1. **Revert the size change**: Set the persistence size back to the previous (larger) value in your values and
   upgrade the release again, so the PVC spec matches the actual volume size.
2. **Verify the PVC**: Check that the PVC's `spec.resources.requests.storage` again matches the capacity of the
   underlying volume (e.g. with `kubectl get pvc -n <namespace>` and your storage provider's tools).
3. **If the PVC is stuck or the controller has applied a smaller size**: Consult your Kubernetes distribution and
   storage provider documentation. In many cases, manually editing the PVC to restore the correct larger
   `spec.resources.requests.storage` and ensuring the Persistent Volume capacity is unchanged can recover the
   state. Do not reduce the actual volume capacity on the storage backend.

**Persistent Volume replacement by an external PVC resizer job**

An external PVC resizer job can replace OpenSearch PVCs with a new size, larger or smaller. The job records the
previous size in the `pvc-changed-by-job-from` annotation of each replaced PVC and leaves the OpenSearch
StatefulSets and Deployments scaled to 0. The rolling update deployment that follows brings the pods back.

The deployment must be run with the persistence size parameters already set to the new size. To protect against a stale
value, the Helm chart looks up the OpenSearch and curator PVCs in the release namespace while rendering. If a PVC has
the `pvc-changed-by-job-from` annotation and its `spec.resources.requests.storage` differs from the size in the chart
values, the render fails and nothing is changed in the cluster:

```text
Error: PVC <pvc-name> size after resize job is <actual-size> but <parameter> is <chart-size>
```

All PVCs are checked at once. If several of them have a stale size, one error lists every one of them, separated by `; `.

The check covers the following PVCs and parameters:

| PVC                                          | Parameter                           |
|----------------------------------------------|-------------------------------------|
| `pvc-<master-statefulset>-<n>`               | `opensearch.master.persistence.size`  |
| `pvc-<release-fullname>-data-<n>`            | `opensearch.data.persistence.size`    |
| `pvc-<release-fullname>-arbiter-<n>`         | `opensearch.arbiter.persistence.size` |
| `pvc-<release-fullname>-snapshots`           | `opensearch.snapshots.size`           |
| `pvc-<release-fullname>-curator`             | `curator.storage.size`                |

Sizes are compared as strings, so storage sizes must be specified in `Gi` (for example, `5Gi`). A PVC is not checked
when the chart does not use it: persistence of the role is disabled, or an existing claim is used without static
Persistent Volumes. Claims supplied with `opensearch.snapshots.persistentVolumeClaim` or
`curator.storage.persistentVolumeClaim` are not checked either, nor are StatefulSet PVCs with an ordinal at or above the
replica count. With external OpenSearch only the curator PVC is checked. The whole check is skipped when the chart is
rendered without cluster access (`helm template` or a client-side `--dry-run`). The deployer needs permission to get
PVCs in the release namespace.

**Note**: Argo CD renders the chart with `helm template`, so the check does not run there, but the resource migration
job still runs and removes the annotation. Set the size parameters to the new values before you synchronize the
application.

To fix the error, set every parameter named in the message to the size of its PVC and run the deployment again.

After the chart has rendered, the pre-deploy [resource migration](#resource-migration) job removes the
`pvc-changed-by-job-from` annotation from every PVC in the release namespace that has it, including PVCs that the check
does not cover, and keeps their other annotations. A rejected size stops the deployment at rendering, so the annotation
stays. The job runs before the release resources are applied: if the deployment fails after the job, the annotation is
already removed and the next deployment is not checked. The operator neither compares sizes nor removes the annotation.

If `resourceMigration.enabled` is `false`, the annotation stays, and a later change of the size parameter is rejected.
Remove the annotation manually after a successful deployment:

```bash
kubectl annotate pvc <pvc-name> -n <namespace> pvc-changed-by-job-from-
```

According to the specified parameters, the `Pod Scheduler` distributes pods to the necessary Kubernetes nodes. For more information, refer to [Pod Scheduler](#pod-scheduler) section.

### Installation Modes

#### Joint

The OpenSearch `joint` installation mode implies that each node has `master`, `data`, and `client` roles.

#### Separate

The OpenSearch `separate` installation mode implies that each node either has one of the `master`, `data`, and
`client` roles or a combination of the two. For example, OpenSearch installation has 3 `master` nodes, 2 `data` nodes
and 2 `client` nodes, or 3 nodes with `data` and `master` roles and 2 `client` nodes.

If `data` and `master` nodes are separated, it is important to specify persistent storages not only for `data` nodes but also for `master` nodes.
The size of persistent storage for a `master` node should be small. For example, `1Gi`.

#### Deployment With Arbiter Node

OpenSearch `arbiter` nodes installed to Kubernetes nodes different from `master` provide stability of the OpenSearch cluster if `master` nodes go down.

**Important**: `arbiter` nodes do not store any indices data, but still need PV to work, the size of persistent storage for `arbiter` node should be small.

## Kubernetes

* It is required to upgrade the component before upgrading Kubernetes. Follow the information in tags regarding
  Kubernetes certified versions.
* `vm.max_map_count` should be set to `262144`. To do this, use the following command on all Kubernetes nodes, where OpenSearch is running:

   ```bash
   sysctl -w vm.max_map_count=262144
   ```

  If you deploy OpenSearch to manage Kubernetes cloud, add this command as a custom command of Kubernetes node initialization.

* For instance, custom user scripts for Amazon EKS are [EKS Launch Templates](https://docs.aws.amazon.com/eks/latest/userguide/launch-templates.html).

  This operation can be performed automatically during the installation if `opensearch.sysctl.enabled` is set to "true", but it requires the permission to run `privileged` containers for the cluster.

  **Attention**: Running `privileged` containers is usually denied for public clouds.

  To run `privileged` containers, refer to the [Deployment Permissions](#deployment-permissions) section.

* If you install OpenSearch service on OpenDistro Elasticsearch service, execute the steps from [Migration from OpenDistro Elasticsearch](#migration-from-opendistro-elasticsearch).
* Persistent volumes should be created for `master` nodes in the `joint` mode and for `master` and `data` nodes in the `separate` mode.

## OpenShift

* It is required to upgrade the component before upgrading OpenShift. Follow the information in tags regarding OpenShift certified versions.
* `vm.max_map_count` should be set to `262144`. To do this, use the following command on all OpenShift nodes, where OpenSearch is running:

   ```bash
   sysctl -w vm.max_map_count=262144
   ```

  This operation can be performed automatically during the installation if `opensearch.sysctl.enabled` is set to "true", but it requires the permission to run `privileged` containers for the cluster.

  To run `privileged` containers, refer to the [Deployment Permissions](#deployment-permissions) section.
* The following annotations should be specified for the project:

  ```sh
  oc annotate --overwrite ns ${OS_PROJECT} openshift.io/sa.scc.supplemental-groups="1000/1000"
  oc annotate --overwrite ns ${OS_PROJECT} openshift.io/sa.scc.uid-range="1000/1000"
  ```

* If you install OpenSearch on OpenDistro Elasticsearch service, execute the steps from [Migration from OpenDistro Elasticsearch](#migration-from-opendistro-elasticsearch).
* Persistent volumes should be created for `master` nodes in the `joint` mode and for `master` and `data` nodes in the `separate` mode.

## Google Cloud

1. Follow the guide at <https://www.elastic.co/guide/en/elasticsearch/reference/8.4/repository-gcs.html#repository-gcs-using-service-account> to create a JSON service account file.
2. Create the secret with JSON in the `opensearch` namespace. For example:

    ```yaml
    kind: Secret
    apiVersion: v1
    metadata:
      name: opensearch-gcs-secret
      namespace: opensearch
    data:
      key: >-
        ewogICJ0eXBlIjogInNlcnZpY2VfYWNjb3VudCIsCiAgInByb2plY3RfaWQiOiAidGVzdC1wcm9qZWN0IiwKICAicHJpdmF0ZV9rZXlfaWQiOiAidGVzdC1rZXkiLAogICJwcml2YXRlX2tleSI6ICItLS0tLUJFR0lOIFBSSVZBVEUgS0VZLS0tLS1cbk1JSUV2Z0lCQURBTkJnay4uLi5vSnl4ZVxuLS0tLS1FTkQgUFJJVkFURSBLRVktLS0tLVxuIiwKICAiY2xpZW50X2VtYWlsIjogInNhLW9wZW5zZWFyY2gtcnctYnVja2V0QHRlc3QtcHJvamVjdC5pYW0uZ3NlcnZpY2VhY2NvdW50LmNvbSIsCiAgImNsaWVudF9pZCI6ICIxMTExMTExMTExMTExMTExMTExMTExMTExMTEiLAogICJhdXRoX3VyaSI6ICJodHRwczovL2FjY291bnRzLmdvb2dsZS5jb20vby9vYXV0aDIvYXV0aCIsCiAgInRva2VuX3VyaSI6ICJodHRwczovL29hdXRoMi5nb29nbGVhcGlzLmNvbS90b2tlbiIsCiAgImF1dGhfcHJvdmlkZXJfeDUwOV9jZXJ0X3VybCI6ICJodHRwczovL3d3dy5nb29nbGVhcGlzLmNvbS9vYXV0aDIvdjEvY2VydHMiLAogICJjbGllbnRfeDUwOV9jZXJ0X3VybCI6ICJodHRwczovL3d3dy5nb29nbGVhcGlzLmNvbS9yb2JvdC92MS9tZXRhZGF0YS94NTA5L3NhLW9wZW5zZWFyY2gtcnctYnVja2V0JTQwdGVzdC1wcm9qZWN0LmlhbS5nc2VydmljZWFjY291bnQuY29tIgp9
    type: Opaque
    ```

3. Set `opensearch.snapshots.s3.gcs.secretName` and `opensearch.snapshots.s3.gcs.secretKey` parameters during the installation:

    ```yaml
    opensearch:
      snapshots:
        s3:
          gcs:
            secretName: "opensearch-gcs-secret"
            secretKey: "key"
    ```

## AWS

For more information, refer to the [Integration With Amazon OpenSearch](/docs/public/managed/amazon.md#prerequisites) section.

# Best Practices and Recommendations

## OpenSearch Configurations

### Automatic Index Creation

It is recommended to disable automatic index creation for OpenSearch and create indices with corresponding request on applications side.
The automatic index creation may lead to unexpected index with default settings and shards which could lead to incorrect behaviour.

To disable automatic index creation you need to specify the following deployment parameter for OpenSearch and perform upgrade operation:

```yaml
opensearch:
  config:
    action.auto_create_index: false
```

To check is automatic index creation enabled or not in runtime you can execute the following request:

```bash
GET /_cluster/settings?include_defaults=true
```

And check the property: `auto_create_index`.

To disable automatic index creation in runtime you need to execute the following request:

```bash
PUT /_cluster/settings
{
   "persistent":{
      "action.auto_create_index": false
   }
}
```

**Note:** Automatic index creation is disabled by default (`opensearch.config.action.auto_create_index: false`) start from `opensearch-service:release-2024.4-1.12.0`.

## Index Configurations

### Global Index Settings by Pattern

The `opensearch.indexSettings` parameter lets you declaratively apply and maintain index-level settings across all non-system indices matching a name pattern.
The operator applies these settings every 300 seconds, which means settings are re-applied to any new indices that appear after deployment.

Each entry in the array has two fields:

- `pattern` — an OpenSearch index name pattern (e.g. `*` for all indices, `*data*` for indices containing `data`).
- `settings` — a flat map of index setting keys to values.

Entries are applied in order. When multiple entries match the same index, later entries override earlier ones for the keys they specify.

System indices (names starting with `.`) are always excluded and are never modified.

**Example:**

```yaml
opensearch:
  config:
    cluster.routing.allocation.node_concurrent_outgoing_recoveries: 2
    cluster.routing.allocation.node_concurrent_incoming_recoveries: 2
    indices.recovery.max_bytes_per_sec: "20mb"

  indexSettings:
    - pattern: "*"
      settings:
        index.translog.durability: "async"
        index.translog.sync_interval: "30s"
        index.translog.flush_threshold_size: "1gb"

    - pattern: "*data*"
      settings:
        index.translog.durability: "async"
        index.translog.sync_interval: "15s"
        index.translog.flush_threshold_size: "1gb"
```

**Important:** Removing a key from `settings` does **not** reset it in OpenSearch. The setting retains its last applied value until explicitly reset.
To reset a setting to the OpenSearch default, set its value to `null`:

```yaml
opensearch:
  indexSettings:
    - pattern: "*"
      settings:
        index.translog.sync_interval: null
```

### Number of Shards

The overall goal of choosing a number of shards is to distribute an index evenly across all data nodes in the cluster. However, these shards should not be too large or too numerous.
A general guideline is to try to keep shard size between:

* 10–30 GiB for workloads that prioritize low search latency
* 30–50 GiB for write-heavy workloads such as log analytics
* 20 shards per 1 GB of heap

Only performance testing different numbers of shards and different shard sizes can determine the optimal number of shards for your index.

The full recommendations you can find in [Size your shards](https://www.elastic.co/guide/en/elasticsearch/reference/current/size-your-shards.html) and [Sizing OpenSearch](https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html).

### Index Templates

OpenSearch provides API for manage [Index Templates](https://opensearch.org/docs/latest/im-plugin/index-templates/), and it still provides API for [legacy elasticsearch templates](https://www.elastic.co/guide/en/elasticsearch/reference/current/indices-templates-v1.html).

Both API, new composable index templates (`/_index_template`) and legacy templates (`/_template`) are available now and can be used by applications,
but composable index templates have more features and more priority than legacy.

New OpenSearch index templates offer enhanced modularity, improved prioritization for layered configurations, and a more user-friendly API, ensuring better management and future-proofing
for index configurations. The new index templates are in line with OpenSearch's evolving features and capabilities.
Using them ensures compatibility with current and future versions of OpenSearch, along with support for the latest functionalities.

We strongly recommend to use only actual composable index templates (`/_index_template`) API and migrate current legacy templates.

## HWE

The provided values do not guarantee that these values are correct for all cases.
It is a general recommendation. The resources should be calculated and estimated for each project case with a test load on the SVT stand, especially the HDD size.

The Amazon guide suggests starting a configuration with 2 vCPU cores and 8 GiB of memory for every 100 GiB of storage requirement.
For more information, refer to [https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html].

### Small

Recommended for development purposes, PoC, and demos. For 40 shards and 50Gb of indexed data.

| Module                      | CPU   | RAM, Gi | Storage, Gb |
|-----------------------------|-------|---------|-------------|
| OpenSearch (x3)             | 1     | 4       | 100         |
| Dashboards                  | 0.1   | 0.5     | 0           |
| OpenSearch Monitoring       | 0.2   | 0.2     | 0           |
| OpenSearch DBaaS adapter    | 0.2   | 0.1     | 0           |
| Elasticsearch DBaaS Adapter | 0.2   | 0.1     | 0           |
| OpenSearch Curator          | 0.2   | 0.2     | 50          |
| OpenSearch Operator         | 0.1   | 0.2     | 0           |
| Disaster Recovery           | 0.1   | 0.1     | 0           |
| Pod Scheduler               | 0.1   | 0.1     | 0           |
| Status Provisioner          | 0.1   | 0.1     | 0           |
| TLS init job                | 0.1   | 0.1     | 0           |
| **Total (Rounded)**         | **5** | **14**  | **350**     |

<details>
<summary>Click to expand YAML</summary>

```yaml
dashboards:
  resources:
    requests:
      cpu: 100m
      memory: 512M
    limits:
      cpu: 200m
      memory: 512M
global:
  disasterRecovery:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
operator:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 256Mi
opensearch:
  config:
    cluster.routing.allocation.node_concurrent_outgoing_recoveries: 2
    cluster.routing.allocation.node_concurrent_incoming_recoveries: 2
    indices.recovery.max_bytes_per_sec: "20mb"
  indexSettings:
    - pattern: "*"
      settings:
        index.translog.durability: "async"
        index.translog.sync_interval: "30s"
        index.translog.flush_threshold_size: "1gb"
  master:
    javaOpts: "-Xms2048m -Xmx2048m"
    resources:
      requests:
        cpu: 1
        memory: 4Gi
      limits:
        cpu: 1
        memory: 4Gi
  tlsInit:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
podScheduler:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 128Mi
monitoring:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
dbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
elasticsearchDbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
curator:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
statusProvisioner:
  resources:
    requests:
      cpu: 50m
      memory: 64Mi
    limits:
      cpu: 100m
      memory: 128Mi
```

</details>

### Medium

Recommended for deployments with average load. For 80 shards and 100Gb of indexed data.

| Module                      | CPU   | RAM, Gi | Storage, Gb |
|-----------------------------|-------|---------|-------------|
| OpenSearch (x3)             | 2     | 8       | 200         |
| Dashboards                  | 0.1   | 0.5     | 0           |
| OpenSearch Monitoring       | 0.2   | 0.2     | 0           |
| OpenSearch DBaaS adapter    | 0.2   | 0.1     | 0           |
| Elasticsearch DBaaS Adapter | 0.2   | 0.1     | 0           |
| OpenSearch Curator          | 0.2   | 0.2     | 100         |
| OpenSearch Operator         | 0.1   | 0.2     | 0           |
| Disaster Recovery           | 0.1   | 0.1     | 0           |
| Pod Scheduler               | 0.1   | 0.1     | 0           |
| Status Provisioner          | 0.1   | 0.1     | 0           |
| TLS init job                | 0.1   | 0.1     | 0           |
| **Total (Rounded)**         | **8** | **26**  | **600**     |

<details>
<summary>Click to expand YAML</summary>

```yaml
dashboards:
  resources:
    requests:
      cpu: 100m
      memory: 512M
    limits:
      cpu: 200m
      memory: 512M
global:
  disasterRecovery:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
operator:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 256Mi
opensearch:
  config:
    opensearch.config.indices.memory.index_buffer_size: 20%
  master:
    javaOpts: "-Xms4096m -Xmx4096m"
    resources:
      requests:
        cpu: 2
        memory: 8Gi
      limits:
        cpu: 2
        memory: 8Gi
  tlsInit:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
podScheduler:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 128Mi
monitoring:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
dbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
elasticsearchDbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
curator:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
statusProvisioner:
  resources:
    requests:
      cpu: 50m
      memory: 64Mi
    limits:
      cpu: 100m
      memory: 128Mi
```

</details>

### Large

Recommended for deployments with high workload and a large amount of data. For 160 shards and 200Gb of indexed data.

| Module                      | CPU    | RAM, Gi | Storage, Gb |
|-----------------------------|--------|---------|-------------|
| OpenSearch (x3)             | 4      | 16      | 200         |
| Dashboards                  | 0.1    | 0.5     | 0           |
| OpenSearch Monitoring       | 0.2    | 0.2     | 0           |
| OpenSearch DBaaS adapter    | 0.2    | 0.1     | 0           |
| Elasticsearch DBaaS Adapter | 0.2    | 0.1     | 0           |
| OpenSearch Curator          | 0.2    | 0.2     | 200         |
| OpenSearch Operator         | 0.1    | 0.2     | 0           |
| Disaster Recovery           | 0.1    | 0.1     | 0           |
| Pod Scheduler               | 0.1    | 0.1     | 0           |
| Status Provisioner          | 0.1    | 0.1     | 0           |
| TLS init job                | 0.1    | 0.1     | 0           |
| **Total (Rounded)**         | **14** | **50**  | **800**     |

<details>
<summary>Click to expand YAML</summary>

```yaml
dashboards:
  resources:
    requests:
      cpu: 100m
      memory: 512M
    limits:
      cpu: 200m
      memory: 512M
global:
  disasterRecovery:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
operator:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 256Mi
opensearch:
  config:
    opensearch.config.indices.memory.index_buffer_size: 30%
  master:
    javaOpts: "-Xms8192m -Xmx8192m"
    resources:
      requests:
        cpu: 4
        memory: 16Gi
      limits:
        cpu: 4
        memory: 16Gi
  tlsInit:
    resources:
      requests:
        cpu: 50m
        memory: 128Mi
      limits:
        cpu: 100m
        memory: 128Mi
podScheduler:
  resources:
    requests:
      cpu: 50m
      memory: 128Mi
    limits:
      cpu: 100m
      memory: 128Mi
monitoring:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
dbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
elasticsearchDbaasAdapter:
  resources:
    requests:
      cpu: 200m
      memory: 128Mi
    limits:
      cpu: 200m
      memory: 128Mi
curator:
  resources:
    requests:
      cpu: 200m
      memory: 256Mi
    limits:
      cpu: 200m
      memory: 256Mi
statusProvisioner:
  resources:
    requests:
      cpu: 50m
      memory: 64Mi
    limits:
      cpu: 100m
      memory: 128Mi
```

</details>

**NOTE:** the following scaling may include additional OpenSearch replicas (universal or data).

# Configure OpenSearch and Dashboards

OpenSearch node configuration and OpenSearch Dashboards configuration are delivered through the values of the
**`opensearch-service`** Helm chart: OpenSearch properties are the values of the `opensearch` section,
Dashboards properties are the values of the `dashboards` section. Use this section when the change has to survive
redeploys — that is, in any environment delivered through the deployment pipeline (App Deployer, deployment tooling)
or through plain `helm upgrade`.

## Configure OpenSearch

### OpenSearch Properties

OpenSearch node properties — discovery, cluster settings, thread pools, index defaults and similar — are set through
the `opensearch.config` value. The value is a map: each key is the exact property name from the
[OpenSearch YAML configuration reference](https://docs.opensearch.org/latest/install-and-configure/configuring-opensearch/index/),
each value is a scalar.

Example — disable automatic index creation and cap the number of shards per node:

```yaml
opensearch:
  config:
    action.auto_create_index: false
    cluster.max_shards_per_node: 40
```

Keep in mind the following:

* Write property names exactly as in the OpenSearch documentation.
* `opensearch.config` is rendered into the `opensearch.yml` file of every OpenSearch pod, so only the properties that
  OpenSearch accepts in `opensearch.yml` belong here.

After editing the deployment parameters, redeploy the `opensearch-service` chart through your delivery mechanism, for
example, `helm upgrade`. The chart renders the map into the `opensearch.yml` file, stores it in the
`<name>-config` Secret, and every pod reads the new properties after restart due to `opensearch/config-checksum` annotation change.

### Logging and JVM

Logging and JVM properties are set through dedicated values, each delivered to the pods together with the other node
configuration files through the same `<name>-config` Secret:

| Value                        | Delivered as                                    | Purpose                                                                                                            |
|------------------------------|-------------------------------------------------|--------------------------------------------------------------------------------------------------------------------|
| `opensearch.loggingConfig`   | the `logging.yml` file                          | OpenSearch logging configuration (log levels, loggers).                                                            |
| `opensearch.log4jConfig`     | the `log4j2.properties` file                    | Log4j2 properties.                                                                                                 |
| `opensearch.<role>.javaOpts` | the `OPENSEARCH_JAVA_OPTS` environment variable | The Java options of the pods of the role (`master`, `arbiter`, `data`, `client`), for example `-Xms718m -Xmx718m`. |

Example — raise the JVM heap of the data nodes:

```yaml
opensearch:
  data:
    javaOpts: "-Xms4g -Xmx4g"
```

The same `opensearch/config-checksum` annotation rolls the node pods when `logging.yml` or `log4j2.properties`
change, and a change of `javaOpts` updates the pod template as well, so the pods of the corresponding role are
restarted.

**Note**: Keep the `-Xms` and `-Xmx` values of `javaOpts` equal, as the OpenSearch documentation recommends for the
JVM heap.

### Index Settings

`opensearch.indexSettings` applies index settings to the already created indices without a cluster restart. The value
is a list of entries; each entry has a `pattern` and a `settings` map of index setting keys to values:

```yaml
opensearch:
  indexSettings:
    - pattern: "*data*"
      settings:
        index.refresh_interval: "30s"
```

The operator applies the entries to all matching non-system indices periodically, every 300 seconds, without restarting the nodes.
Entries are applied in order; later entries override earlier ones for overlapping indices.

**Important**: `opensearch.indexSettings` is separate from `opensearch.yml` — it changes the per-index settings of the
existing indices, not the node-level properties. Removing a key from `settings` does not reset it in OpenSearch:
set the value to `null` to reset it to the OpenSearch default, for example `index.translog.sync_interval: null`.

### What Not to Do

The following do not survive redeploys and must not be used to change OpenSearch parameters in deployed environments:

- **Direct changes of the cluster settings** via the OpenSearch REST API (`PUT /_cluster/settings` with `persistent`
  or `transient`). Such changes live only in the cluster state and are not reflected in the values of the
  `opensearch-service` chart. The chart values are the single source of truth of the deployment: they are what every
  deployment run and `helm upgrade` renders, so the running configuration silently drifts from the deployed one. Set
  the property through [OpenSearch Properties](#opensearch-properties) instead.
- **Editing `opensearch.yml`, `logging.yml` or the other configuration files inside a node pod.** The files are
  mounted from the `<name>-config` Secret, which is rendered from the chart values: whenever the pod is replaced
  (rolling update, scaling, configuration change), the files come back in the state of the deployed values, and the
  manual edit is lost.
- **Ad-hoc `kubectl edit opensearchservices ...`** against a managed cluster *as a way to change deploy-time
  configuration*. The edit lives only in the live custom resource and drifts on the next deployment run or
  `helm upgrade` of the `opensearch-service` chart.

## Configure OpenSearch Dashboards

### Dashboards Properties

Dashboards properties — the connection to OpenSearch, the server host and port, TLS, telemetry and similar — are set
through the `dashboards.config` value of the `opensearch-service` chart. The value is a map of configuration file
names to their content; the `opensearch_dashboards.yml` entry is the main Dashboards configuration file, with the
property names of the [OpenSearch Dashboards configuration](https://docs.opensearch.org/latest/install-and-configure/configuring-dashboards/).

Example — point Dashboards at the cluster over TLS with the credential placeholders:

```yaml
dashboards:
  enabled: true
  config:
    opensearch_dashboards.yml:
      server:
        host: 0.0.0.0
      opensearch:
        hosts: ["https://<name>-internal:9200"]
        username: __OPENSEARCH_USERNAME__
        password: __OPENSEARCH_PASSWORD__
        ssl:
          verificationMode: full
```

If `dashboards.config` is not set, the chart renders a default `opensearch_dashboards.yml` into the same ConfigMap.
The entries support the credential placeholders `__OPENSEARCH_USERNAME__`, `__OPENSEARCH_PASSWORD__`, `__COOKIE_PASS__`
and `__KEY_PASSPHRASE__`, which the Dashboards entrypoint replaces with the values of the corresponding pod secrets
on every pod start.

After editing the deployment parameters, redeploy the `opensearch-service` chart through your delivery mechanism, for
example, `helm upgrade`. The chart renders the map into the `<name>-dashboards-config` ConfigMap, which is mounted
read-only into the Dashboards pod; the Dashboards pod reads the new configuration after restart due to `configchecksum`
annotation change.

### What Not to Do

The following do not survive redeploys and must not be used to change Dashboards parameters in deployed environments:

- **Editing `opensearch_dashboards.yml` inside the Dashboards pod.** The file is rebuilt from the
  `<name>-dashboards-config` ConfigMap on every pod start, and the ConfigMap is rendered from the `dashboards` chart
  values on every deployment, so a manual edit is lost on the next pod restart or `helm upgrade`.
- **Ad-hoc `kubectl edit opensearchservices ...`** against a managed cluster *as a way to change deploy-time
  configuration*. The edit lives only in the live custom resource and drifts on the next deployment run or
  `helm upgrade` of the `opensearch-service` chart.

# Parameters

This section lists the configurable parameters of the OpenSearch chart and their default values.

| Parameter                  | Type   | Mandatory | Default value | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
|----------------------------|--------|-----------|---------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `nameOverride`             | string | no        | opensearch    | The name for all OpenSearch resources (Services, StatefulSets, and so on) if the `fullnameOverride` parameter is not specified.                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `fullnameOverride`         | string | no        | opensearch    | The base name for all OpenSearch resources (Services, StatefulSets, and so on). **Important**: If you modify this parameter, you always need to add the `CUSTOM_RESOURCE_NAME` parameter with the same value when deploying.                                                                                                                                                                                                                                                                                                                                 |
| `pvc.metadata.annotations` | object | no        | {}            | The annotations added to all OpenSearch persistent volume claims (master, arbiter, data nodes and curator/snapshots). Master, data, and arbiter PVCs annotations (merged with the per-role `opensearch.<master/data/arbiter>.persistence.annotations`) are added to StatefulSet `volumeClaimTemplates`: new PVCs get them at creation, and on upgrade the `resource-migrator` recreates any StatefulSet whose desired PVC annotations changed (with `--cascade=orphan`) and patches the existing PVCs to match (requires `resourceMigration.enabled: true`). |

## Cloud Integration Parameters

| Parameter                              | Type    | Mandatory | Default value      | Description                                                                                                                             |
|----------------------------------------|---------|-----------|--------------------|-----------------------------------------------------------------------------------------------------------------------------------------|
| STORAGE_RWO_CLASS                      | string  | yes       | `""`               | This parameter specifies the storage class for OpenSearch nodes (master, arbiter, data).                                                |
| STORAGE_RWX_CLASS                      | string  | no        | `""`               | This parameter specifies the name of shared storage class to store OpenSearch snapshots.                                                |
| INFRA_OPENSEARCH_REPLICAS              | integer | no        | `3`                | This parameter specifies the number of OpenSearch nodes (master, arbiter, data and client).                                             |
| DBAAS_ENABLED                          | boolean | no        | `false`            | Whether the installation of OpenSearch DBaaS adapter is to be enabled.                                                                  |
| API_DBAAS_ADDRESS                      | string  | no        | `""`               | The address of DBaaS aggregator, which should register physical database, in the format `<protocol>://<aggregator>.<namespace>:<port>`. |
| DBAAS_CLUSTER_DBA_CREDENTIALS_USERNAME | string  | no        | `""`               | The name of user for DBaaS aggregator's registration API.                                                                               |
| DBAAS_CLUSTER_DBA_CREDENTIALS_PASSWORD | string  | no        | `""`               | The password of user for DBaaS aggregator's registration API.                                                                           |
| INFRA_OPENSEARCH_USERNAME              | string  | yes       | `""`               | The username of the OpenSearch user with `admin` privileges.                                                                            |
| INFRA_OPENSEARCH_PASSWORD              | string  | yes       | `""`               | The password of the OpenSearch user with `admin` privileges.                                                                            |
| MONITORING_ENABLED                     | boolean | no        | `true`             | Specifies whether OpenSearch Monitoring component is to be deployed or not.                                                             |
| PRODUCTION_MODE                        | boolean | no        | `false`            | Whether OpenSearch client ingress is to be enabled.                                                                                     |
| SERVER_HOSTNAME                        | string  | no        | `""`               | This parameter specifies OpenSearch client ingress host.                                                                                |
| INFRA_OPENSEARCH_FS_GROUP              | string  | no        | `""`               | This parameter specifies fs group for OpenSearch curator.                                                                               |
| INFRA_RESTRICTED_ENVIRONMENT           | boolean | no        | `false`            | Specifies whether the OpenSearch service is to be deployed in restricted environment.                                                   |
| GATEWAY_SYSTEM_TYPE                    | string  | no        | `"legacy-ingress"` | Identifies whether to deploy HTTPRoute or Ingress resources, or both.                                                                   |

**Note**: The `GATEWAY_SYSTEM_TYPE` parameter is not defined in the `values.yaml` of the `opensearch-service` chart, because it is
passed by the deployment tooling at deploy time. If it is not set, `legacy-ingress` is used by default, so only `Ingress`
resources are created. The parameter defines which resources are created for external access to OpenSearch Dashboards and the OpenSearch client:

| `GATEWAY_SYSTEM_TYPE` value                 | Created resources                                                                                                                                                                                                |
|---------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Not set (default) or `legacy-ingress`       | Only `Ingress`. `HTTPRoute` resources are not created even if `dashboards.envoyGateway.enabled` or `opensearch.client.envoyGateway.enabled` is `true`.                                                           |
| `gateway-api-default`                       | Only Gateway API `HTTPRoute`. `Ingress` resources are not created even if `dashboards.ingress.enabled` or `opensearch.client.ingress.enabled` is `true`.                                                         |
| `legacy-ingress,gateway-api-default`        | Both `Ingress` and `HTTPRoute`. Each `Ingress` gets the `gateway-api-converter.netcracker.com/ignore: "true"` annotation, so the Gateway API converter skips it because a native `HTTPRoute` already exists.     |
| Any other value                             | Neither `Ingress` nor `HTTPRoute` is created.                                                                                                                                                                    |

## Global

| Parameter                                    | Type    | Mandatory | Default value                                                              | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
|----------------------------------------------|---------|-----------|----------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `global.clusterName`                         | string  | no        | opensearch                                                                 | The name of the OpenSearch cluster.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `global.psp.create`                          | boolean | no        | false                                                                      | Whether `PodSecurityPolicy` is to be created and used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `global.velero.preHookBackupEnabled`         | boolean | no        | true                                                                       | Whether Velero backup pre-hook with the OpenSearch flush command is to be enabled. If the parameter is set to "true", OpenSearch initiates data flushing to store all `unflushed` data on the disk before the Velero backup procedure. For more information about Velero backup hooks, see [https://velero.io/docs/v1.9/backup-hooks/](https://velero.io/docs/v1.9/backup-hooks/).                                                                                                                                                                         |
| `global.velero.timeout`                      | string  | no        | 600s                                                                       | The time to wait for the command from `pre.hook.backup.velero.io/command` annotation to execute. The hook is considered in error if the command exceeds the timeout.                                                                                                                                                                                                                                                                                                                                                                                       |
| `global.customLabels`                        | object  | no        | {}                                                                         | The custom labels for all pods that are related to the OpenSearch service. These labels can be overridden by the component `customLabel` parameter.                                                                                                                                                                                                                                                                                                                                                                                                        |
| `global.securityContext`                     | object  | no        | {}                                                                         | The pod-level security attributes and common container settings for all pods that are related to the OpenSearch Service. These security contexts can be overridden by the component `securityContext` parameter.                                                                                                                                                                                                                                                                                                                                           |
| `global.tls.enabled`                         | boolean | no        | false                                                                      | Whether TLS is to be enabled for all OpenSearch services. For more information about TLS, refer to the [TLS Encryption](/docs/public/tls.md) section.                                                                                                                                                                                                                                                                                                                                                                                                      |
| `global.tls.cipherSuites`                    | list    | no        | []                                                                         | The list of cipher suites that are used to negotiate the security settings for a network connection using a TLS or SSL network protocol. By default, all the available cipher suites are supported.                                                                                                                                                                                                                                                                                                                                                        |
| `global.tls.generateCerts.enabled`           | boolean | no        | true                                                                       | Whether TLS certificates are to be generated. This parameter is taken into account only if the `global.tls.enabled` parameter is set to "true".                                                                                                                                                                                                                                                                                                                                                                                                            |
| `global.tls.generateCerts.certProvider`      | string  | no        | cert-manager                                                               | The provider used for TLS certificates' generation. The possible values are "cert-manager" and "dev".                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `global.tls.generateCerts.durationDays`      | integer | no        | 365                                                                        | The TLS certificates' validity period in days.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `global.tls.generateCerts.clusterIssuerName` | string  | no        | ""                                                                         | The name of the `ClusterIssuer` resource. If the parameter is not set or empty, the `Issuer` resource is created in the current Kubernetes namespace. It is used when the `global.tls.generateCerts.certProvider` parameter is set to "cert-manager".                                                                                                                                                                                                                                                                                                      |
| `global.tls.renewCerts`                      | boolean | no        | true                                                                       | Whether to renew development certificates if they expire in less than 10 years.                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `global.externalOpensearch.enabled`          | boolean | no        | false                                                                      | Whether external OpenSearch is to be used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `global.externalOpensearch.url`              | string  | no        | ""                                                                         | The URL (with protocol) of external OpenSearch. For example, `https://external-opensearch.eks.amazon.com`.                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `global.externalOpensearch.username`         | string  | no        | ""                                                                         | The username of the external OpenSearch user to connect. The user must have full permissions to the cluster and manage roles and role mappings.                                                                                                                                                                                                                                                                                                                                                                                                            |
| `global.externalOpensearch.password`         | string  | no        | ""                                                                         | The password of the external OpenSearch user to connect. The user must have full permissions to the cluster and manage roles and role mappings.                                                                                                                                                                                                                                                                                                                                                                                                            |
| `global.externalOpensearch.nodesCount`       | integer | no        | 3                                                                          | The total number of external OpenSearch nodes (data and master).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `global.externalOpensearch.dataNodesCount`   | integer | no        | 3                                                                          | The number of external OpenSearch data nodes. If master and data nodes are the same, the same value should be used.                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `global.externalOpensearch.tlsSecretName`    | string  | no        | ""                                                                         | The secret which contains REST TLS certificates. If you set an ingress URL in `global.externalOpensearch.url`, then you need to create the secret with an ingress certificate. **Important**: the specified secret should exist before deployment. If the secret key names differ from the default of the `opensearch.tls.rest.existingCertSecretCertSubPath`, `opensearch.tls.rest.existingCertSecretKeySubPath`, `opensearch.tls.rest.existingCertSecretRootCASubPath` parameters, then it's also necessary to specify actual value for that parameters. |
| `global.externalOpensearch.applyConfig`      | boolean | no        | false                                                                      | Whether to apply configurations from parameter `global.externalOpensearch.config` to external OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `global.externalOpensearch.config`           | object  | no        | See in [values.yaml](/operator/charts/helm/opensearch-service/values.yaml) | The configuration of common properties for external OpenSearch. For more information, see [Configuring OpenSearch](https://opensearch.org/docs/latest/install-and-configure/configuring-opensearch/index/).                                                                                                                                                                                                                                                                                                                                                |
| `global.cloudIntegrationEnabled`             | boolean | no        | true                                                                       | The parameter specifies whether to apply global cloud parameters instead of parameters described in OpenSearch service in accordance with Cloud Passport and CLoud Infra Passport. If it is set to `false` or global parameter is absent, corresponding parameter from OpenSearch service is applied.                                                                                                                                                                                                                                                      |
| `global.imagePullSecrets`                    | list    | no        | []                                                                         | The list of references to secrets in the same namespace to use for pulling any of the images used by the all containers.                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `global.restrictedEnvironment`               | boolean | no        | false                                                                      | Whether the OpenSearch service is to be deployed in restricted environment. If it is set to `true`, necessary cluster entities (`Cluster Role`, `Cluster Role Binding`, `Pod Security Policy`) are not created automatically.                                                                                                                                                                                                                                                                                                                              |

### Disaster Recovery

| Parameter                                                                  | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                          |
|----------------------------------------------------------------------------|---------|-----------|--------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `global.disasterRecovery.image`                                            | string  | no        | Calculates automatically | The image of the OpenSearch Disaster Recovery container.                                                                                                                                                                                                                                                             |
| `global.disasterRecovery.tls.enabled`                                      | boolean | no        | true                     | Whether TLS is to be enabled for Disaster Recovery Daemon. This parameter is taken into account only if the `global.tls.enabled` parameter is set to "true". For more information about TLS, refer to the [TLS Encryption](/docs/public/tls.md) section.                                                             |
| `global.disasterRecovery.tls.certificates.crt`                             | string  | no        | ""                       | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                           |
| `global.disasterRecovery.tls.certificates.key`                             | string  | no        | ""                       | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                           |
| `global.disasterRecovery.tls.certificates.ca`                              | string  | no        | ""                       | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                   |
| `global.disasterRecovery.tls.secretName`                                   | string  | no        | ""                       | The secret that contains TLS certificates. It is required if TLS for Disaster Recovery Daemon is enabled and certificates' generation is disabled.                                                                                                                                                                   |
| `global.disasterRecovery.tls.cipherSuites`                                 | list    | no        | []                       | The list of cipher suites that are used to negotiate the security settings for a network connection using a TLS or SSL network protocol. If this parameter is not specified, cipher suites are taken from the `global.tls.cipherSuites` parameter.                                                                   |
| `global.disasterRecovery.tls.subjectAlternativeName.additionalDnsNames`    | list    | no        | []                       | The list of additional DNS names to be added to the `Subject Alternative Name` field of a TLS certificate.                                                                                                                                                                                                           |
| `global.disasterRecovery.tls.subjectAlternativeName.additionalIpAddresses` | list    | no        | []                       | The list of additional IP addresses to be added to the `Subject Alternative Name` field of a TLS certificate.                                                                                                                                                                                                        |
| `global.disasterRecovery.httpAuth.enabled`                                 | boolean | no        | false                    | Whether site manager authentication is to be enabled.                                                                                                                                                                                                                                                                |
| `global.disasterRecovery.httpAuth.smSecureAuth`                            | boolean | no        | false                    | Whether the `smSecureAuth` mode is enabled for Site Manager or not.                                                                                                                                                                                                                                                  |
| `global.disasterRecovery.httpAuth.smNamespace`                             | string  | no        | site-manager             | The name of the Kubernetes namespace where the site manager is located.                                                                                                                                                                                                                                              |
| `global.disasterRecovery.httpAuth.smServiceAccountName`                    | string  | no        | ""                       | The name of the Kubernetes service account where the site manager is used.                                                                                                                                                                                                                                           |
| `global.disasterRecovery.httpAuth.restrictedEnvironment`                   | boolean | no        | false                    | Whether the `system:auth-delegator` cluster role is to be bound to the OpenSearch operator service account.                                                                                                                                                                                                          |
| `global.disasterRecovery.httpAuth.customAudience`                          | string  | no        | sm-services              | The name of custom audience for rest API token, that is used to connect with services. It is necessary if Site Manager installed with `smSecureAuth=true` and has applied custom audience (`sm-services` by default). It is considered if `global.disasterRecovery.httpAuth.smSecureAuth` parameter is set to `true` |
| `global.disasterRecovery.mode`                                             | string  | no        | ""                       | The mode of OpenSearch Disaster Recovery installation. If you do not specify this parameter, the service is deployed in the regular mode, not the Disaster Recovery mode. The possible values are "active", "standby", and "disable".                                                                                |
| `global.disasterRecovery.indicesPattern`                                   | string  | no        | *                        | The regular expression used to find OpenSearch indices for cross cluster replication.                                                                                                                                                                                                                                |
| `global.disasterRecovery.remoteCluster`                                    | string  | no        | ""                       | The URL of the `active` OpenSearch service. For example, `opensearch.opensearch-service.svc.cluster-2.local:9300`.                                                                                                                                                                                                   |
| `global.disasterRecovery.siteManagerEnabled`                               | boolean | no        | true                     | Whether creation of a Kubernetes Custom Resource for `SiteManager` is to be enabled. This property is used for inner developers' purposes.                                                                                                                                                                           |
| `global.disasterRecovery.siteManagerApiGroup`                              | string  | no        | netcracker.com           | The `apiGroup` used for `SiteManager` resource.                                                                                                                                                                                                                                                                      |
| `global.disasterRecovery.timeout`                                          | integer | no        | 600                      | The timeout for a switchover.                                                                                                                                                                                                                                                                                        |
| `global.disasterRecovery.afterServices`                                    | list    | no        | []                       | The list of `SiteManager` names for services after which the OpenSearch service switchover is to be run.                                                                                                                                                                                                             |
| `global.disasterRecovery.replicationWatcherEnabled`                        | boolean | no        | false                    | Whether the Replication Watcher feature is to be enabled. It periodically checks that replication on the `standby` side is running correctly and restarts the replication if something goes wrong.                                                                                                                   |
| `global.disasterRecovery.replicationWatcherIntervalSeconds`                | integer | no        | 30                       | The interval in seconds to check the replication status by Replication Watcher.                                                                                                                                                                                                                                      |
| `global.disasterRecovery.deleteFollowerIndex`                              | boolean | no        | true                     | Whether the follower index is automatically deleted whenever the corresponding leader index is deleted.                                                                                                                                                                                                              |
| `global.disasterRecovery.serviceExport.enabled`                            | boolean | no        | false                    | Whether the `net.gke.io/v1 ServiceExport` resource is to be created. It should be set to "true" only on the GKE cluster with configured MCS. If it is enabled, the `global.disasterRecovery.serviceExport.region` parameter should also be specified.                                                                |
| `global.disasterRecovery.serviceExport.region`                             | string  | no        | ""                       | The region of the cloud where the current instance of OpenSearch service is installed. For example, `us-central`. It should be specified if `global.disasterRecovery.serviceExport.enabled` is set to "true".                                                                                                        |
| `global.disasterRecovery.resources.requests.cpu`                           | string  | no        | 25m                      | The minimum number of CPUs the disaster recovery daemon container should use.                                                                                                                                                                                                                                        |
| `global.disasterRecovery.resources.requests.memory`                        | string  | no        | 32Mi                     | The minimum amount of memory the disaster recovery daemon container should use.                                                                                                                                                                                                                                      |
| `global.disasterRecovery.resources.limits.cpu`                             | string  | no        | 100m                     | The maximum number of CPUs the disaster recovery daemon container should use.                                                                                                                                                                                                                                        |
| `global.disasterRecovery.resources.limits.memory`                          | string  | no        | 128Mi                    | The maximum amount of memory the disaster recovery daemon container should use.                                                                                                                                                                                                                                      |

## Dashboards

| Parameter                                            | Type    | Mandatory | Default value                                                                | Description                                                                                                                                                                                                                                                                                                        |
|------------------------------------------------------|---------|-----------|------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dashboards.enabled`                                 | boolean | no        | false                                                                        | Whether the installation of Dashboards is to be enabled.                                                                                                                                                                                                                                                           |
| `dashboards.dockerImage`                             | string  | no        | Calculates automatically                                                     | The docker image of dashboards.                                                                                                                                                                                                                                                                                    |
| `dashboards.imagePullPolicy`                         | string  | no        | Always                                                                       | The image pull policy for the dashboards' container.                                                                                                                                                                                                                                                               |
| `dashboards.imagePullSecrets`                        | list    | no        | []                                                                           | The list of references to secrets in the same namespace to use for pulling any of the images used by the dashboards' container.                                                                                                                                                                                    |
| `dashboards.updateStrategy`                          | string  | no        | Recreate                                                                     | The strategy used to replace old pods by new ones. The possible values are "Recreate" and "RollingUpdate".                                                                                                                                                                                                         |
| `dashboards.replicas`                                | integer | no        | 1                                                                            | The number of dashboards' instances.                                                                                                                                                                                                                                                                               |
| `dashboards.resources.requests.cpu`                  | string  | no        | 100m                                                                         | The minimum number of CPUs the dashboards' container should use.                                                                                                                                                                                                                                                   |
| `dashboards.resources.requests.memory`               | string  | no        | 512M                                                                         | The minimum amount of memory the dashboards' container should use.                                                                                                                                                                                                                                                 |
| `dashboards.resources.limits.cpu`                    | string  | no        | 200m                                                                         | The maximum number of CPUs the dashboards' container should use.                                                                                                                                                                                                                                                   |
| `dashboards.resources.limits.memory`                 | string  | no        | 512M                                                                         | The maximum amount of memory the dashboards' container should use.                                                                                                                                                                                                                                                 |
| `dashboards.opensearchHosts`                         | string  | no        | `<protocol>://<name>-internal:9200`                                          | The OpenSearch hosts for dashboards to connect.                                                                                                                                                                                                                                                                    |
| `dashboards.secretMounts`                            | list    | no        | []                                                                           | The list of secrets and their paths to mount inside the dashboards' pod.                                                                                                                                                                                                                                           |
| `dashboards.extraEnvs`                               | list    | no        | []                                                                           | The list of extra environment variables to add inside the dashboards' pod.                                                                                                                                                                                                                                         |
| `dashboards.envFrom`                                 | list    | no        | []                                                                           | The list of sources to populate environment variables in the dashboards' container.                                                                                                                                                                                                                                |
| `dashboards.extraVolumes`                            | list    | no        | []                                                                           | The list of extra volumes to add inside the dashboards' pod.                                                                                                                                                                                                                                                       |
| `dashboards.extraVolumeMounts`                       | list    | no        | []                                                                           | The list of extra volume mounts to add inside the dashboards' pod.                                                                                                                                                                                                                                                 |
| `dashboards.extraInitContainers`                     | list    | no        | []                                                                           | The list of extra init containers to add inside the dashboards' pod.                                                                                                                                                                                                                                               |
| `dashboards.extraContainers`                         | list    | no        | []                                                                           | The list of extra containers to add inside the dashboards' pod.                                                                                                                                                                                                                                                    |
| `dashboards.ingress.enabled`                         | boolean | no        | false                                                                        | Whether the dashboards' ingress is to be enabled.                                                                                                                                                                                                                                                                  |
| `dashboards.ingress.annotations`                     | object  | no        | {}                                                                           | The annotations for the dashboards' ingress.                                                                                                                                                                                                                                                                       |
| `dashboards.ingress.className`                       | string  | no        | ""                                                                           | The class name of the dashboards' ingress.                                                                                                                                                                                                                                                                         |
| `dashboards.ingress.hosts`                           | list    | no        | [{"host": "chart-example.local", "paths": [{"path": "/"}]}]                  | The list of hostnames for the dashboards' ingress.                                                                                                                                                                                                                                                                 |
| `dashboards.ingress.tls`                             | list    | no        | []                                                                           | The list of TLS configurations for the dashboards' ingress.                                                                                                                                                                                                                                                        |
| `dashboards.envoyGateway.enabled`                    | boolean | no        | true                                                                         | Enables creation of a Gateway API HTTPRoute resource to expose OpenSearch Dashboards through Envoy Gateway.                                                                                                                                                                                                        |
| `dashboards.envoyGateway.host`                       | string  | no        | ""                                                                           | Specifies the hostname used in the generated HTTPRoute for accessing OpenSearch Dashboards. If this value is empty, the first entry from `dashboards.ingress.hosts` will be used.                                                                                                                                  |
| `dashboards.envoyGateway.parentRefs`                 | list    | no        | [{"name": "default-external-gateway", "namespace": "gateway-system"}]        | List of Gateway resources that the generated HTTPRoute for OpenSearch Dashboards will attach to.                                                                                                                                                                                                                   |
| `dashboards.service.type`                            | string  | no        | ClusterIP                                                                    | The type of the dashboards' service.                                                                                                                                                                                                                                                                               |
| `dashboards.service.port`                            | integer | no        | 5601                                                                         | The port that is used for the dashboards' service.                                                                                                                                                                                                                                                                 |
| `dashboards.service.loadBalancerIP`                  | string  | no        | ""                                                                           | The load balancer IP that is used for the dashboards' service.                                                                                                                                                                                                                                                     |
| `dashboards.service.nodePort`                        | string  | no        | ""                                                                           | The node port that is used for the dashboards' service.                                                                                                                                                                                                                                                            |
| `dashboards.service.labels`                          | object  | no        | {}                                                                           | The labels that are to be specified on the dashboards' service.                                                                                                                                                                                                                                                    |
| `dashboards.service.annotations`                     | object  | no        | {}                                                                           | The annotations that are to be specified on the dashboards' service.                                                                                                                                                                                                                                               |
| `dashboards.service.loadBalancerSourceRanges`        | list    | no        | []                                                                           | The client IPs for which traffic is not restricted through cloud-provider load-balancer.                                                                                                                                                                                                                           |
| `dashboards.service.httpPortName`                    | string  | no        | http                                                                         | The name of the HTTP port for the dashboards' service.                                                                                                                                                                                                                                                             |
| `dashboards.config`                                  | object  | no        | {}                                                                           | The configuration of dashboards (`dashboards.yml`).                                                                                                                                                                                                                                                                |
| `dashboards.nodeSelector`                            | object  | no        | {}                                                                           | The selector that defines the nodes where dashboards' pods are scheduled on.                                                                                                                                                                                                                                       |
| `dashboards.tolerations`                             | list    | no        | []                                                                           | The list of toleration policies for the dashboards' pod in the `JSON` format.                                                                                                                                                                                                                                      |
| `dashboards.affinity`                                | object  | no        | {}                                                                           | The affinity scheduling rules in the `JSON` format.                                                                                                                                                                                                                                                                |
| `dashboards.priorityClassName`                       | string  | no        | ""                                                                           | The priority class to be used by the dashboards' pod. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/). |
| `dashboards.opensearchAccount.secret`                | string  | no        | ""                                                                           | The name of the secret with the dashboards' server user as configured in `dashboards.yml`.                                                                                                                                                                                                                         |
| `dashboards.opensearchAccount.keyPassphrase.enabled` | boolean | no        | false                                                                        | Whether mounting in key passphrase for `opensearchAccount` is to be enabled.                                                                                                                                                                                                                                       |
| `dashboards.labels`                                  | object  | no        | {}                                                                           | The labels that are to be specified on dashboards' pod.                                                                                                                                                                                                                                                            |
| `dashboards.hostAliases`                             | list    | no        | []                                                                           | The list of hosts and IPs that are injected into the dashboards' pod's hosts file.                                                                                                                                                                                                                                 |
| `dashboards.serverHost`                              | string  | no        | 0.0.0.0                                                                      | The host of the dashboards' server.                                                                                                                                                                                                                                                                                |
| `dashboards.serviceAccount.create`                   | boolean | no        | true                                                                         | Whether the default service account for dashboards is to be created.                                                                                                                                                                                                                                               |
| `dashboards.serviceAccount.name`                     | string  | no        | ""                                                                           | The name for the dashboards' service account. If it is empty and the `dashboards.serviceAccount.create` parameter is set to "true", a name is generated using the fullname template.                                                                                                                               |
| `dashboards.podAnnotations`                          | object  | no        | {}                                                                           | The annotations for the dashboards' pod.                                                                                                                                                                                                                                                                           |
| `dashboards.podSecurityContext`                      | object  | no        | {}                                                                           | The pod-level security attributes and common container settings for the dashboards' pod.                                                                                                                                                                                                                           |
| `dashboards.securityContext`                         | object  | no        | {"capabilities": {"drop": ["ALL"]}, "runAsNonRoot": true, "runAsUser": 1000} | The container-level security attributes and common container settings for the dashboards' container.                                                                                                                                                                                                               |

Where:

* `<protocol>` is the OpenSearch protocol.
* `<name>` is the value of the `fullnameOverride` parameter.

## Operator

| Parameter                            | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                     |
|--------------------------------------|---------|-----------|--------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `operator.dockerImage`               | string  | no        | Calculates automatically | The docker image of OpenSearch Service Operator.                                                                                                                                                                                                                                                                |
| `operator.replicas`                  | integer | no        | 1                        | The number of OpenSearch Service Operator pods.                                                                                                                                                                                                                                                                 |
| `operator.reconcilePeriod`           | integer | no        | 60                       | The maximum delay in seconds before the next reconciliation call.                                                                                                                                                                                                                                               |
| `operator.logLevel`                  | string  | no        | info                     | The log level for the OpenSearch Service Operator. Set to `debug` to enable debug logging.                                                                                                                                                                                                                      |
| `operator.tolerations`               | list    | no        | []                       | The list of toleration policies for OpenSearch Service Operator pods.                                                                                                                                                                                                                                           |
| `operator.affinity`                  | object  | no        | {}                       | The affinity scheduling rules in the `JSON` format.                                                                                                                                                                                                                                                             |
| `operator.customLabels`              | object  | no        | {}                       | The custom labels for the OpenSearch Service Operator pod.                                                                                                                                                                                                                                                      |
| `operator.securityContext`           | object  | no        | {}                       | The pod-level security attributes and common container settings for the OpenSearch Service operator pod.                                                                                                                                                                                                        |
| `operator.resources.requests.cpu`    | string  | no        | 25m                      | The minimum number of CPUs the operator container should use.                                                                                                                                                                                                                                                   |
| `operator.resources.requests.memory` | string  | no        | 128Mi                    | The minimum amount of memory the operator container should use.                                                                                                                                                                                                                                                 |
| `operator.resources.limits.cpu`      | string  | no        | 100m                     | The maximum number of CPUs the operator container should use.                                                                                                                                                                                                                                                   |
| `operator.resources.limits.memory`   | string  | no        | 128Mi                    | The maximum amount of memory the operator container should use.                                                                                                                                                                                                                                                 |
| `operator.priorityClassName`         | string  | no        | ""                       | The priority class to be used by the operator pod. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/). |

## OpenSearch

| Parameter                                                     | Type    | Mandatory | Default value                                                              | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
|---------------------------------------------------------------|---------|-----------|----------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.discoveryOverride`                                | string  | no        | ""                                                                         | The possibility to override the `discovery.seed_hosts` environment variable that allows a second aliased deployment to find the cluster.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `opensearch.compatibilityModeEnabled`                         | boolean | no        | true                                                                       | Whether the compatibility mode is to be enabled.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.gcLoggingEnabled`                                 | boolean | no        | false                                                                      | Whether garbage collection logging is to be enabled for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.performanceAnalyzerEnabled`                       | boolean | no        | true                                                                       | Whether the OpenSearch Performance Analyzer plugin is to be running.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.rollingUpdate`                                    | boolean | no        | false                                                                      | Whether operator performs rolling update on its own in accordance with [guide](#operator-rolling-upgrade-feature). Otherwise Kubernetes performs rolling upgrade in accordance with default StatefulSet policy.                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `opensearch.readinessTimeout`                                 | string  | no        | 800s                                                                       | The timeout for OpenSearch readiness check in operator. The value is a sequence of decimal numbers, each with optional fraction and a unit suffix, such as "300ms", "1.5h" or "2h45m". Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".                                                                                                                                                                                                                                                                                                                                                                                           |
| `opensearch.securityConfig.enabled`                           | boolean | no        | true                                                                       | Whether custom [security configs](https://opensearch.org/docs/latest/security/configuration/index/) are to be used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.securityConfig.path`                              | string  | no        | /usr/share/opensearch/config/opensearch-security                           | The path to the files of security configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.securityConfig.authc.basic.username`              | string  | yes       | ""                                                                         | The username of the OpenSearch user with `admin` privileges.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `opensearch.securityConfig.authc.basic.password`              | string  | yes       | ""                                                                         | The password of the OpenSearch user with `admin` privileges. The value should be at least 8 characters long and contain at least one uppercase letter, one lowercase letter, one digit, and one special character.                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.securityConfig.authc.oidc.openid_connect_url`     | string  | no        | ""                                                                         | The URL of OpenID Connect Identity Provider's well-known endpoint. If it is specified, the OpenID Connect authentication is enabled. For example, `"http://idp:8080/.well-known/openid-configuration"`.                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.securityConfig.authc.oidc.subject_key`            | string  | no        | preferred_username                                                         | The key in the JSON payload that stores the user's name. If it is not defined, the subject registered claim is used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.securityConfig.authc.oidc.roles_key`              | string  | no        | preferred_username                                                         | The key in the JSON payload that stores the user's roles. The value of this key must be a comma-separated list of roles. It is required only if you want to use roles in the JWT.                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.securityConfig.actionGroupsSecret`                | string  | no        | ""                                                                         | The name of the secret with [action_groups.yml](https://opensearch.org/docs/latest/security/configuration/yaml/#action_groupsyml) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.securityConfig.configSecret`                      | string  | no        | ""                                                                         | The name of the secret with [config.yml](https://opensearch.org/docs/latest/security/configuration/configuration/) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.securityConfig.internalUsersSecret`               | string  | no        | ""                                                                         | The name of the secret with [internal_users.yml](https://opensearch.org/docs/latest/security/configuration/yaml/#internal_usersyml) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.securityConfig.rolesSecret`                       | string  | no        | ""                                                                         | The name of the secret with [roles.yml](https://opensearch.org/docs/latest/security/configuration/yaml/#rolesyml) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.securityConfig.rolesMappingSecret`                | string  | no        | ""                                                                         | The name of the secret with [roles_mapping.yml](https://opensearch.org/docs/latest/security/configuration/yaml/#roles_mappingyml) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.securityConfig.tenantsSecret`                     | string  | no        | ""                                                                         | The name of the secret with [tenants.yml](https://opensearch.org/docs/latest/security/configuration/yaml/#tenantsyml) configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.securityConfig.config.securityConfigSecret`       | string  | no        | ""                                                                         | The name of the secret for security configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.securityConfig.config.data`                       | object  | no        | {}                                                                         | The security configuration for OpenSearch in the JSON format.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.securityConfig.enhancedSecurityPlugin.enabled`    | boolean | no        | true                                                                       | Whether to enable enhanced security plugin for OpenSearch DBaaS adapter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `opensearch.securityConfig.ldap.enabled`                      | boolean | no        | false                                                                      | Whether to enable LDAP integration for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.securityConfig.ldap.host`                         | string  | no        | ""                                                                         | LDAP server host.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.securityConfig.ldap.enableSsl`                    | boolean | no        | false                                                                      | Whether to use LDAPS.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.securityConfig.ldap.trustedCerts`                 | object  | no        | []                                                                         | The list of LDAPS TLS certificates for OpenSearch as map in `key: value` format. Each entry use `key` as certificate name and `value` as certificate, `value` must be base64 encoded.                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.securityConfig.ldap.managerDn`                    | string  | no        | ""                                                                         | LDAP username.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.securityConfig.ldap.managerPassword`              | string  | no        | ""                                                                         | LDAP password.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.securityConfig.ldap.search.base`                  | string  | no        | ""                                                                         | LDAP search base, for example `"DC=testad,DC=local"`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.securityConfig.ldap.search.filter`                | string  | no        | ""                                                                         | LDAP search filter, for example `"(&(objectClass=user)(cn={0}))"`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.securityConfig.ldap.search.usernameAttribute`     | string  | no        | ""                                                                         | Name of the attribute used to look for the username in the directory entry. If set to null, the DN is used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `opensearch.securityConfig.ldap.search.userrolename`          | string  | no        | ""                                                                         | If the roles/groups of a user are not stored in the groups subtree, but as an attribute of the user's directory entry, this parameter will be used as attribute to look for the role name.                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.securityConfig.ldap.search.roleSearchEnabled`     | boolean | no        | false                                                                      | Whether to enable role search for LDAP integration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.securityConfig.ldap.search.rolebase`              | string  | no        | ""                                                                         | Specifies the subtree in the directory where role/group information is stored in LDAP.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `opensearch.securityConfig.ldap.search.rolesearch`            | string  | no        | ""                                                                         | The actual LDAP query that the Security plugin executes when trying to determine the roles of a user.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.securityConfig.ldap.search.rolename`              | string  | no        | ""                                                                         | The attribute of the role entry that should be used as the role name.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.securityConfig.ldap.rolemappings`                 | list    | no        | []                                                                         | The list of LDAP rolemappings for OpenSearch in the `YAML` format. Each entry should contain `role_name` in string format and `backend_roles` as list of strings.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.securityContextCustom`                            | object  | no        | {}                                                                         | The pod-level security attributes and common container settings for OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.extraEnvs`                                        | list    | no        | []                                                                         | The list of extra environment variables to be passed to OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `opensearch.extraInitContainers`                              | list    | no        | []                                                                         | The list of extra init containers to be passed to OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.extraVolumes`                                     | list    | no        | []                                                                         | The list of extra volumes to be passed to OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.extraVolumeMounts`                                | list    | no        | []                                                                         | The list of extra volume mounts to be passed to OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.initContainer.dockerImage`                        | string  | no        | Calculates automatically                                                   | The docker image of OpenSearch init containers.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `opensearch.sysctl.enabled`                                   | boolean | no        | false                                                                      | Whether the `initContainer` parameter to set `sysctl` to `vm.max_map_count` is to be enabled. This operation requires permissions to run `privileged` containers. The information about such permissions you can find in [Deployment Permissions](#deployment-permissions) section.                                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.fixmount.enabled`                                 | boolean | no        | false                                                                      | Whether `initContainer` to fix mount permissions is to be enabled. It is not required if you set `fsGroup` via `securityContext`. This operation requires permissions to run `privileged` actions. For information about such permissions, refer to the [Deployment Permissions](#deployment-permissions) section.                                                                                                                                                                                                                                                                                                                               |
| `opensearch.fixmount.securityContext`                         | object  | no        | {}                                                                         | The pod-level security attributes and common container settings for `fixmount` init container in OpenSearch pods.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `opensearch.tls.enabled`                                      | boolean | no        | true                                                                       | Whether TLS is to be enabled for REST layer of OpenSearch. It is recommended to keep this parameter to `true`, because OpenSearch does not support some types of security configurations on REST layer without encryption. For more information about TLS, refer to the [TLS Encryption](/docs/public/tls.md) section.                                                                                                                                                                                                                                                                                                                           |
| `opensearch.tls.cipherSuites`                                 | list    | no        | []                                                                         | The list of cipher suites that are used to negotiate the security settings for a network connection using a TLS or SSL network protocol. If this parameter is not specified, cipher suites are taken from the `global.tls.cipherSuites` parameter.                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.tls.generateCerts.enabled`                        | boolean | no        | true                                                                       | Whether OpenSearch certificates are to be generated. This parameter is taken into account only if the `global.tls.generateCerts.enabled` parameter is set to "true".                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.tls.subjectAlternativeName.additionalDnsNames`    | list    | no        | []                                                                         | The list of additional DNS names to be added to the `Subject Alternative Name` field of the REST TLS certificate for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.tls.subjectAlternativeName.additionalIpAddresses` | list    | no        | []                                                                         | The list of additional IP addresses to be added to the `Subject Alternative Name` field of the REST TLS certificate for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.tls.transport.certificates.crt`                   | string  | no        | ""                                                                         | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.transport.certificates.key`                   | string  | no        | ""                                                                         | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.transport.certificates.ca`                    | string  | no        | ""                                                                         | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.tls.transport.existingCertSecret`                 | string  | no        | ""                                                                         | The name of the secret that contains the transport certificates. If the value is not specified, the secret with transport certificates named `<fullname>-transport-certs` is created, where `<fullname>` is the OpenSearch full name.                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.tls.rest.certificates.crt`                        | string  | no        | ""                                                                         | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.rest.certificates.key`                        | string  | no        | ""                                                                         | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.rest.certificates.ca`                         | string  | no        | ""                                                                         | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.tls.rest.existingCertSecret`                      | string  | no        | ""                                                                         | The name of the secret that contains the OpenSearch REST certificates. If the value is not specified, the secret with admin certificates named `<fullname>-rest-certs` is created, where `<fullname>` is the OpenSearch full name.                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.tls.admin.certificates.crt`                       | string  | no        | ""                                                                         | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.admin.certificates.key`                       | string  | no        | ""                                                                         | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.tls.admin.certificates.ca`                        | string  | no        | ""                                                                         | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.tls.admin.existingCertSecret`                     | string  | no        | ""                                                                         | The name of the secret that contains admin users' OpenSearch certificates. If the value is not specified, the secret with admin certificates named `<fullname>-admin-certs` is created, where `<fullname>` is the OpenSearch full name.                                                                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.tlsInit.resources.requests.cpu`                   | string  | no        | 25m                                                                        | The minimum number of CPUs the job for TLS initialization should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.tlsInit.resources.requests.memory`                | string  | no        | 128Mi                                                                      | The minimum amount of memory the job for TLS initialization should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.tlsInit.resources.limits.cpu`                     | string  | no        | 100m                                                                       | The maximum number of CPUs the job for TLS initialization should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.tlsInit.resources.limits.memory`                  | string  | no        | 128Mi                                                                      | The maximum amount of memory the job for TLS initialization should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.audit`                                            | object  | no        | {}                                                                         | The configuration of audit properties for OpenSearch. For more information, see [Audit Guide](/docs/public/audit.md).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.config`                                           | object  | no        | See in [values.yaml](/operator/charts/helm/opensearch-service/values.yaml) | The configuration of common properties for OpenSearch (`opensearch.yml`). For more information, see [Modifying the YAML files](https://opensearch.org/docs/latest/security/configuration/yaml/#opensearchyml).                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.indexSettings`                                    | array   | no        | []                                                                         | A list of index setting entries to apply periodically (every 300 seconds) to all non-system indices matching each `pattern`. Each entry has a `pattern` field (OpenSearch index name pattern, e.g. `*` or `*data*`) and a `settings` field (a map of index setting keys to values). Entries are applied in order; later entries override earlier ones for overlapping indices. System indices (names starting with `.`) are always excluded. **Important:** removing a key from `settings` does NOT reset it in OpenSearch — you must set the value to `null` to reset it to the OpenSearch default (e.g. `index.translog.sync_interval: null`). |
| `opensearch.log4jConfig`                                      | object  | no        | {}                                                                         | The configuration of `log4j` properties for OpenSearch (`log4j2.properties`).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.loggingConfig`                                    | object  | no        | See in [values.yaml](/operator/charts/helm/opensearch-service/values.yaml) | The configuration of logging properties for OpenSearch (`logging.yml`).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.transportKeyPassphrase.enabled`                   | boolean | no        | false                                                                      | Whether OpenSearch transport key passphrase is required.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `opensearch.transportKeyPassphrase.passPhrase`                | string  | no        | ""                                                                         | The transport key passphrase for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `opensearch.sslKeyPassphrase.enabled`                         | boolean | no        | false                                                                      | Whether OpenSearch SSL key passphrase is required.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.sslKeyPassphrase.passPhrase`                      | string  | no        | ""                                                                         | The SSL key passphrase for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `opensearch.maxMapCount`                                      | integer | no        | 262144                                                                     | The value of `max_map_count` for OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `opensearch.dockerImage`                                      | string  | no        | Calculates automatically                                                   | The docker image of OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `opensearch.dockerTlsInitImage`                               | string  | no        | Calculates automatically                                                   | The docker image of OpenSearch TLS init container.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.imagePullPolicy`                                  | string  | no        | Always                                                                     | The image pull policy for OpenSearch containers. The possible values are "Always", "IfNotPresent", or "Never".                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.configDirectory`                                  | string  | no        | /usr/share/opensearch/config                                               | The location of OpenSearch configuration.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.serviceAccount.create`                            | boolean | no        | true                                                                       | Whether the default service account for OpenSearch is to be created and used.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.serviceAccount.name`                              | string  | no        | ""                                                                         | The name of the OpenSearch service account.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |

### Master Nodes

| Parameter                                              | Type    | Mandatory | Default value                                                                                               | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
|--------------------------------------------------------|---------|-----------|-------------------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.master.enabled`                            | boolean | no        | true                                                                                                        | Whether the OpenSearch master nodes are to be enabled.                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.master.replicas`                           | integer | no        | 3                                                                                                           | The number of OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.master.updateStrategy`                     | string  | no        | "RollingUpdate"                                                                                             | The strategy used to replace old pods by new ones. The possible values are `OnDelete` and `RollingUpdate`. If OpenSearch is deployed in `joint` mode with enabled `opensearch.rollingUpdate` parameter, then the default value is `OnDelete` and operator will perform rolling upgrade in accordance with [guide](#operator-rolling-upgrade-feature). Otherwise `RollingUpgrade` is used and Kubernetes performs rolling upgrade in accordance with StatefulSet default flow. |
| `opensearch.master.persistence.enabled`                | boolean | no        | true                                                                                                        | Whether persistent storage is to be enabled on OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.master.persistence.existingClaim`          | string  | no        | ""                                                                                                          | The name of the existing persistent volume claim for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.master.persistence.subPath`                | string  | no        | ""                                                                                                          | The subdirectory of the volume to mount to.                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.persistence.storageClass`           | string  | yes       | -                                                                                                           | The storage class name that is used for OpenSearch master nodes. If it is set to `-`, dynamic provisioning is disabled. If it is empty or set to `null`, the default provisioner is chosen.                                                                                                                                                                                                                                                                                   |
| `opensearch.master.persistence.persistentVolumes`      | list    | no        | []                                                                                                          | The list of predefined persistent volumes for OpenSearch master nodes. The number of persistent volumes should be equal to `opensearch.master.replicas` parameter. If `hostPath` PVs are used, the `nodes` parameters is also should be specified.                                                                                                                                                                                                                            |
| `opensearch.master.persistence.nodes`                  | list    | no        | []                                                                                                          | The list of Kubernetes node names to assign OpenSearch master nodes. The number of nodes should be equal to `opensearch.master.replicas` parameter. It should not be used with `storageClass` pod assignment.                                                                                                                                                                                                                                                                 |
| `opensearch.master.persistence.accessModes`            | list    | no        | ["ReadWriteOnce"]                                                                                           | The list of access modes of persistent volumes for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.persistence.size`                   | string  | no        | 5Gi                                                                                                         | The size of persistent volumes for OpenSearch master nodes. PVC **extension** is supported for the **joint** scheme when StorageClass has `allowVolumeExpansion: true`. **Reduction** is not supported. See [Persistent Volume Extension and Reduction](#persistent-volume-extension-and-reduction).                                                                                                                                                                          |
| `opensearch.master.persistence.annotations`            | object  | no        | {}                                                                                                          | The annotations of persistent volumes for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.master.resources.requests.cpu`             | string  | no        | 250m                                                                                                        | The minimum number of CPUs the OpenSearch master node container should use.                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.resources.requests.memory`          | string  | no        | 2Gi                                                                                                         | The minimum number of memory the OpenSearch master node container should use.                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.master.resources.limits.cpu`               | string  | no        | 1                                                                                                           | The maximum number of CPUs the OpenSearch master node container should use.                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.resources.limits.memory`            | string  | no        | 4Gi                                                                                                         | The maximum number of memory the OpenSearch master node container should use.                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.master.javaOpts`                           | string  | no        | -Xms718m -Xmx718m                                                                                           | The Java options that are used for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.podDisruptionBudget.enabled`        | boolean | no        | false                                                                                                       | Whether the disruption budget for OpenSearch master nodes is to be created.                                                                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.podDisruptionBudget.minAvailable`   | integer | no        | 1                                                                                                           | The minimum number or percentage of pods that [should remain scheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                                                                                                                                                              |
| `opensearch.master.podDisruptionBudget.maxUnavailable` | integer | no        |                                                                                                             | The maximum number or percentage of pods that [may be unscheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                                                                                                                                                                   |
| `opensearch.master.readinessProbe`                     | object  | no        | {}                                                                                                          | The configuration of the [readinessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                         |
| `opensearch.master.livenessProbe`                      | object  | no        | {"tcpSocket": {"port": "transport"}, "initialDelaySeconds": 90, "periodSeconds": 20, "failureThreshold": 5} | The configuration of the [livenessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                          |
| `opensearch.master.startupProbe`                       | object  | no        | {}                                                                                                          | The configuration of the [startupProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) for OpenSearch master nodes.                                                                                                                                                                                                                                                                                                   |
| `opensearch.master.imagePullSecrets`                   | list    | no        | []                                                                                                          | The list of references to secrets in the same namespace to use for pulling any of the images used by OpenSearch master containers.                                                                                                                                                                                                                                                                                                                                            |
| `opensearch.master.nodeSelector`                       | object  | no        | {}                                                                                                          | The selector that defines the nodes where the OpenSearch master nodes are scheduled on.                                                                                                                                                                                                                                                                                                                                                                                       |
| `opensearch.master.tolerations`                        | list    | no        | []                                                                                                          | The list of toleration policies for OpenSearch master nodes in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                 |
| `opensearch.master.affinity`                           | object  | no        | <anti_affinity_rule>                                                                                        | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.master.podAnnotations`                     | object  | no        | {}                                                                                                          | The annotations for OpenSearch master pod.                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.master.extraInitContainers`                | list    | no        | []                                                                                                          | The list of extra init containers to add inside the OpenSearch master pod.                                                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.master.extraContainers`                    | list    | no        | []                                                                                                          | The list of extra containers to add inside the OpenSearch master pod.                                                                                                                                                                                                                                                                                                                                                                                                         |
| `opensearch.master.customLabels`                       | object  | no        | {}                                                                                                          | The custom labels for the OpenSearch master pods.                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `opensearch.master.priorityClassName`                  | string  | no        | ""                                                                                                          | The priority class to be used by the OpenSearch master nodes. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                                                                                                                                                    |

Where:

* `<anti_affinity_rule>` is as follows:

  ```yaml
  podAntiAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      - topologyKey: "kubernetes.io/hostname"
        labelSelector:
          matchLabels:
            role: master
  ```

### Arbiter Nodes

| Parameter                                               | Type    | Mandatory | Default value                                                                                               | Description                                                                                                                                                                                                                                                                                                                 |
|---------------------------------------------------------|---------|-----------|-------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.arbiter.enabled`                            | boolean | no        | false                                                                                                       | Whether the OpenSearch arbiter nodes are to be enabled. OpenSearch `arbiter` nodes installed to different Kubernetes nodes than `master` provide cluster stability if `master` nodes goes down. **Important**: `arbiter` pods do not store any indices data.                                                                |
| `opensearch.arbiter.replicas`                           | integer | no        | 1                                                                                                           | The number of OpenSearch arbiter nodes.                                                                                                                                                                                                                                                                                     |
| `opensearch.arbiter.updateStrategy`                     | string  | no        | RollingUpdate                                                                                               | The strategy used to replace old pods by new ones. The possible values are "OnDelete" and "RollingUpdate".                                                                                                                                                                                                                  |
| `opensearch.arbiter.persistence.enabled`                | boolean | no        | true                                                                                                        | Whether persistent storage is to be enabled on OpenSearch arbiter nodes.                                                                                                                                                                                                                                                    |
| `opensearch.arbiter.persistence.existingClaim`          | string  | no        | ""                                                                                                          | The name of the existing persistent volume claim for OpenSearch arbiter nodes.                                                                                                                                                                                                                                              |
| `opensearch.arbiter.persistence.subPath`                | string  | no        | ""                                                                                                          | The subdirectory of the volume to mount to.                                                                                                                                                                                                                                                                                 |
| `opensearch.arbiter.persistence.storageClass`           | string  | no        | -                                                                                                           | The storage class name that is used for OpenSearch arbiter nodes. If it is set to `-`, dynamic provisioning is disabled. If it is empty or set to `null`, the default provisioner is chosen.                                                                                                                                |
| `opensearch.arbiter.persistence.persistentVolumes`      | list    | no        | []                                                                                                          | The list of predefined persistent volumes for OpenSearch arbiter nodes. The number of persistent volumes should be equal to `opensearch.arbiter.replicas` parameter. If `hostPath` PVs are used, the `nodes` parameters is also should be specified.                                                                        |
| `opensearch.arbiter.persistence.nodes`                  | list    | no        | []                                                                                                          | The list of Kubernetes node names to assign OpenSearch arbiter nodes. The number of nodes should be equal to `opensearch.arbiter.replicas` parameter. It should not be used with `storageClass` pod assignment.                                                                                                             |
| `opensearch.arbiter.persistence.accessModes`            | list    | no        | ["ReadWriteOnce"]                                                                                           | The list of access modes of persistent volumes for OpenSearch arbiter nodes.                                                                                                                                                                                                                                                |
| `opensearch.arbiter.persistence.size`                   | string  | no        | 5Gi                                                                                                         | The size of persistent volumes for OpenSearch arbiter nodes.                                                                                                                                                                                                                                                                |
| `opensearch.arbiter.persistence.annotations`            | object  | no        | {}                                                                                                          | The annotations of persistent volumes for OpenSearch arbiter nodes.                                                                                                                                                                                                                                                         |
| `opensearch.arbiter.resources.requests.cpu`             | string  | no        | 250m                                                                                                        | The minimum number of CPUs the OpenSearch arbiter node container should use.                                                                                                                                                                                                                                                |
| `opensearch.arbiter.resources.requests.memory`          | string  | no        | 2Gi                                                                                                         | The minimum number of memory the OpenSearch arbiter node container should use.                                                                                                                                                                                                                                              |
| `opensearch.arbiter.resources.limits.cpu`               | string  | no        | 1                                                                                                           | The maximum number of CPUs the OpenSearch arbiter node container should use.                                                                                                                                                                                                                                                |
| `opensearch.arbiter.resources.limits.memory`            | string  | no        | 4Gi                                                                                                         | The maximum number of memory the OpenSearch arbiter node container should use.                                                                                                                                                                                                                                              |
| `opensearch.arbiter.javaOpts`                           | string  | no        | -Xms718m -Xmx718m                                                                                           | The Java options that are used for OpenSearch arbiter nodes.                                                                                                                                                                                                                                                                |
| `opensearch.arbiter.podDisruptionBudget.enabled`        | boolean | no        | false                                                                                                       | Whether the disruption budget for OpenSearch arbiter nodes is to be created.                                                                                                                                                                                                                                                |
| `opensearch.arbiter.podDisruptionBudget.minAvailable`   | integer | no        | 1                                                                                                           | The minimum number or percentage of pods that [should remain scheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                            |
| `opensearch.arbiter.podDisruptionBudget.maxUnavailable` | integer | no        |                                                                                                             | The maximum number or percentage of pods that [may be unscheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                 |
| `opensearch.arbiter.readinessProbe`                     | object  | no        | {}                                                                                                          | The configuration of the [readinessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch arbiter nodes.                                                                                                                                                      |
| `opensearch.arbiter.livenessProbe`                      | object  | no        | {"tcpSocket": {"port": "transport"}, "initialDelaySeconds": 90, "periodSeconds": 20, "failureThreshold": 5} | The configuration of the [livenessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch arbiter nodes.                                                                                                                                                       |
| `opensearch.arbiter.startupProbe`                       | object  | no        | {}                                                                                                          | The configuration of the [startupProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) for OpenSearch arbiter nodes.                                                                                                                                                |
| `opensearch.arbiter.imagePullSecrets`                   | list    | no        | []                                                                                                          | The list of references to secrets in the same namespace to use for pulling any of the images used by OpenSearch arbiter containers.                                                                                                                                                                                         |
| `opensearch.arbiter.nodeSelector`                       | object  | no        | {}                                                                                                          | The selector that defines the nodes where the OpenSearch arbiter nodes are scheduled on.                                                                                                                                                                                                                                    |
| `opensearch.arbiter.tolerations`                        | list    | no        | []                                                                                                          | The list of toleration policies for OpenSearch arbiter nodes in `JSON` format.                                                                                                                                                                                                                                              |
| `opensearch.arbiter.affinity`                           | object  | no        | <anti_affinity_rule>                                                                                        | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                             |
| `opensearch.arbiter.podAnnotations`                     | object  | no        | {}                                                                                                          | The annotations for OpenSearch arbiter pod.                                                                                                                                                                                                                                                                                 |
| `opensearch.arbiter.extraInitContainers`                | list    | no        | []                                                                                                          | The list of extra init containers to add inside the OpenSearch arbiter pod.                                                                                                                                                                                                                                                 |
| `opensearch.arbiter.extraContainers`                    | list    | no        | []                                                                                                          | The list of extra containers to add inside the OpenSearch arbiter pod.                                                                                                                                                                                                                                                      |
| `opensearch.arbiter.customLabels`                       | object  | no        | {}                                                                                                          | The custom labels for the OpenSearch arbiter pods.                                                                                                                                                                                                                                                                          |
| `opensearch.arbiter.priorityClassName`                  | string  | no        | ""                                                                                                          | The priority class to be used by the OpenSearch arbiter nodes. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/). |

Where:

* `<anti_affinity_rule>` is as follows:

  ```yaml
  podAntiAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      - topologyKey: "kubernetes.io/hostname"
        labelSelector:
          matchLabels:
            role: master
  ```

### Data Nodes

| Parameter                                            | Type    | Mandatory | Default value                                                                                               | Description                                                                                                                                                                                                                                                                                                                                                                                                        |
|------------------------------------------------------|---------|-----------|-------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.data.enabled`                            | boolean | no        | true                                                                                                        | Whether the OpenSearch data nodes are to be enabled.                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.data.dedicatedPod.enabled`               | boolean | no        | false                                                                                                       | Whether dedicated `StatefulSet` for data is to be enabled. Otherwise `master` nodes are used as data storage.                                                                                                                                                                                                                                                                                                      |
| `opensearch.data.replicas`                           | integer | no        | 3                                                                                                           | The number of OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                                                               |
| `opensearch.data.updateStrategy`                     | string  | no        | RollingUpdate                                                                                               | The strategy used to replace old pods by new ones. The possible values are `OnDelete` and `RollingUpdate`. If `opensearch.rollingUpdate` is `true` then `OnDelete` is used by default and operator performs rolling upgrade in accordance with [guide](#operator-rolling-upgrade-feature). Otherwise `RollingUpgrade` is used and Kubernetes performs rolling upgrade in accordance with StatefulSet default flow. |
| `opensearch.data.persistence.enabled`                | boolean | no        | true                                                                                                        | Whether persistent storage is to be enabled on OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.data.persistence.existingClaim`          | string  | no        | ""                                                                                                          | The name of the existing persistent volume claim for OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.data.persistence.subPath`                | string  | no        | ""                                                                                                          | The subdirectory of the volume to mount to.                                                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.data.persistence.storageClass`           | string  | no        | -                                                                                                           | The storage class name that is used for OpenSearch data nodes. If it is set to `-`, dynamic provisioning is disabled. If it is empty or set to `null`, the default provisioner is chosen.                                                                                                                                                                                                                          |
| `opensearch.data.persistence.persistentVolumes`      | list    | no        | []                                                                                                          | The list of predefined persistent volumes for OpenSearch data nodes. The number of persistent volumes should be equal to `opensearch.data.replicas` parameter. If `hostPath` PVs are used, the `nodes` parameters is also should be specified.                                                                                                                                                                     |
| `opensearch.data.persistence.nodes`                  | list    | no        | []                                                                                                          | The list of Kubernetes node names to assign OpenSearch data nodes. The number of nodes should be equal to `opensearch.data.replicas` parameter. It should not be used with `storageClass` pod assignment.                                                                                                                                                                                                          |
| `opensearch.data.persistence.accessModes`            | list    | no        | ["ReadWriteOnce"]                                                                                           | The list of access modes of persistent volumes for OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.persistence.size`                   | string  | no        | 5Gi                                                                                                         | The size of persistent volumes for OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.persistence.annotations`            | object  | no        | {}                                                                                                          | The annotations of persistent volumes for OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                                   |
| `opensearch.data.resources.requests.cpu`             | string  | no        | 250m                                                                                                        | The minimum number of CPUs the OpenSearch data node container should use.                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.resources.requests.memory`          | string  | no        | 2Gi                                                                                                         | The minimum number of memory the OpenSearch data node container should use.                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.data.resources.limits.cpu`               | string  | no        | 1                                                                                                           | The maximum number of CPUs the OpenSearch data node container should use.                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.resources.limits.memory`            | string  | no        | 4Gi                                                                                                         | The maximum number of memory the OpenSearch data node container should use.                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.data.javaOpts`                           | string  | no        | -Xms718m -Xmx718m                                                                                           | The Java options that are used for OpenSearch data nodes.                                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.podDisruptionBudget.enabled`        | boolean | no        | false                                                                                                       | Whether the disruption budget for OpenSearch data nodes is to be created.                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.data.podDisruptionBudget.minAvailable`   | integer | no        | 1                                                                                                           | The minimum number or percentage of pods that [should remain scheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                                                                                                   |
| `opensearch.data.podDisruptionBudget.maxUnavailable` | integer | no        |                                                                                                             | The maximum number or percentage of pods that [may be unscheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                                                                                                        |
| `opensearch.data.readinessProbe`                     | object  | no        | {}                                                                                                          | The configuration of the [readinessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch data nodes.                                                                                                                                                                                                                                                |
| `opensearch.data.livenessProbe`                      | object  | no        | {"tcpSocket": {"port": "transport"}, "initialDelaySeconds": 60, "periodSeconds": 20, "failureThreshold": 5} | The configuration of the [livenessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch data nodes.                                                                                                                                                                                                                                                 |
| `opensearch.data.startupProbe`                       | object  | no        | {}                                                                                                          | The configuration of the [startupProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) for OpenSearch data nodes.                                                                                                                                                                                                                                          |
| `opensearch.data.imagePullSecrets`                   | list    | no        | []                                                                                                          | The list of references to secrets in the same namespace to use for pulling any of the images used by OpenSearch data containers.                                                                                                                                                                                                                                                                                   |
| `opensearch.data.nodeSelector`                       | object  | no        | {}                                                                                                          | The selector that defines the nodes where the OpenSearch data nodes are scheduled on.                                                                                                                                                                                                                                                                                                                              |
| `opensearch.data.tolerations`                        | list    | no        | []                                                                                                          | The list of toleration policies for OpenSearch data nodes in `JSON` format.                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.data.affinity`                           | object  | no        | <anti_affinity_rule>                                                                                        | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.data.podAnnotations`                     | object  | no        | {}                                                                                                          | The annotations for OpenSearch data pod.                                                                                                                                                                                                                                                                                                                                                                           |
| `opensearch.data.customLabels`                       | object  | no        | {}                                                                                                          | The custom labels for the OpenSearch data pods.                                                                                                                                                                                                                                                                                                                                                                    |
| `opensearch.data.priorityClassName`                  | string  | no        | ""                                                                                                          | The priority class to be used by the OpenSearch data nodes. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                                                                                           |

Where:

* `<anti_affinity_rule>` is as follows:

  ```yaml
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
      - weight: 1
        podAffinityTerm:
          topologyKey: "kubernetes.io/hostname"
          labelSelector:
            matchLabels:
              role: data
  ```

### Client Nodes

| Parameter                                              | Type    | Mandatory | Default value                                                                                               | Description                                                                                                                                                                                                                                                                                                                |
|--------------------------------------------------------|---------|-----------|-------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.client.enabled`                            | boolean | no        | true                                                                                                        | Whether the OpenSearch `client`/`ingester` nodes are to be enabled.                                                                                                                                                                                                                                                        |
| `opensearch.client.dedicatedPod.enabled`               | boolean | no        | false                                                                                                       | Whether dedicated `Deployment` for data is to be enabled. Otherwise `master` nodes are used as client/ingest.                                                                                                                                                                                                              |
| `opensearch.client.service.type`                       | string  | no        | ClusterIP                                                                                                   | The type of OpenSearch client service.                                                                                                                                                                                                                                                                                     |
| `opensearch.client.service.annotations`                | object  | no        | {}                                                                                                          | The annotations for OpenSearch client service.                                                                                                                                                                                                                                                                             |
| `opensearch.client.replicas`                           | integer | no        | 3                                                                                                           | The number of OpenSearch client nodes.                                                                                                                                                                                                                                                                                     |
| `opensearch.client.javaOpts`                           | string  | no        | -Xms512m -Xmx512m                                                                                           | The Java options that are used for OpenSearch client nodes.                                                                                                                                                                                                                                                                |
| `opensearch.client.ingress.enabled`                    | boolean | no        | false                                                                                                       | Whether OpenSearch client ingress is to be enabled.                                                                                                                                                                                                                                                                        |
| `opensearch.client.ingress.annotations`                | object  | no        | {}                                                                                                          | The annotations for OpenSearch client ingress.                                                                                                                                                                                                                                                                             |
| `opensearch.client.ingress.className`                  | string  | no        | ""                                                                                                          | The class name for OpenSearch client ingress.                                                                                                                                                                                                                                                                              |
| `opensearch.client.ingress.labels`                     | object  | no        | {}                                                                                                          | The labels for OpenSearch client ingress.                                                                                                                                                                                                                                                                                  |
| `opensearch.client.ingress.path`                       | string  | no        | /                                                                                                           | The path for OpenSearch client ingress.                                                                                                                                                                                                                                                                                    |
| `opensearch.client.ingress.hosts`                      | list    | no        | []                                                                                                          | The list of hosts for OpenSearch client ingress.                                                                                                                                                                                                                                                                           |
| `opensearch.client.ingress.tls`                        | list    | no        | []                                                                                                          | The list of TLS configurations for OpenSearch client ingress.                                                                                                                                                                                                                                                              |
| `opensearch.client.envoyGateway.enabled`               | boolean | no        | false                                                                                                       | Enables creation of a Gateway API HTTPRoute resource to expose the OpenSearch client through Envoy Gateway.                                                                                                                                                                                                                |
| `opensearch.client.envoyGateway.host`                  | string  | no        | ""                                                                                                          | Specifies the hostname used in the generated HTTPRoute for accessing the OpenSearch client API. If this value is empty, the first entry from `opensearch.client.ingress.hosts` will be used.                                                                                                                               |
| `opensearch.client.envoyGateway.parentRefs`            | list    | no        | [{"name": "default-external-gateway", "namespace": "gateway-system"}]                                       | List of Gateway resources that the generated HTTPRoute for OpenSearch client will attach to.                                                                                                                                                                                                                               |
| `opensearch.client.resources.requests.cpu`             | string  | no        | 200m                                                                                                        | The minimum number of CPUs the OpenSearch client node container should use.                                                                                                                                                                                                                                                |
| `opensearch.client.resources.requests.memory`          | string  | no        | 1024Mi                                                                                                      | The minimum number of memory the OpenSearch client node container should use.                                                                                                                                                                                                                                              |
| `opensearch.client.resources.limits.cpu`               | string  | no        | 1                                                                                                           | The maximum number of CPUs the OpenSearch client node container should use.                                                                                                                                                                                                                                                |
| `opensearch.client.resources.limits.memory`            | string  | no        | 1024Mi                                                                                                      | The maximum number of memory the OpenSearch client node container should use.                                                                                                                                                                                                                                              |
| `opensearch.client.podDisruptionBudget.enabled`        | boolean | no        | false                                                                                                       | Whether the disruption budget for OpenSearch client nodes is to be created.                                                                                                                                                                                                                                                |
| `opensearch.client.podDisruptionBudget.minAvailable`   | integer | no        | 1                                                                                                           | The minimum number or percentage of pods that [should remain scheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                           |
| `opensearch.client.podDisruptionBudget.maxUnavailable` | integer | no        |                                                                                                             | The maximum number or percentage of pods that [may be unscheduled](https://kubernetes.io/docs/tasks/run-application/configure-pdb/#think-about-how-your-application-reacts-to-disruptions).                                                                                                                                |
| `opensearch.client.readinessProbe`                     | object  | no        | {}                                                                                                          | The configuration of the [readinessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch client nodes.                                                                                                                                                      |
| `opensearch.client.livenessProbe`                      | object  | no        | {"tcpSocket": {"port": "transport"}, "initialDelaySeconds": 60, "periodSeconds": 20, "failureThreshold": 5} | The configuration of the [livenessProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-probes/) for OpenSearch client nodes.                                                                                                                                                       |
| `opensearch.client.startupProbe`                       | object  | no        | {}                                                                                                          | The configuration of the [startupProbe](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) for OpenSearch client nodes.                                                                                                                                                |
| `opensearch.client.imagePullSecrets`                   | list    | no        | []                                                                                                          | The list of references to secrets in the same namespace to use for pulling any of the images used by OpenSearch client containers.                                                                                                                                                                                         |
| `opensearch.client.nodeSelector`                       | object  | no        | {}                                                                                                          | The selector that defines the nodes where the OpenSearch data nodes are scheduled on.                                                                                                                                                                                                                                      |
| `opensearch.client.tolerations`                        | list    | no        | []                                                                                                          | The list of toleration policies for OpenSearch client nodes in `JSON` format.                                                                                                                                                                                                                                              |
| `opensearch.client.affinity`                           | object  | no        | <anti_affinity_rule>                                                                                        | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                            |
| `opensearch.client.podAnnotations`                     | object  | no        | {}                                                                                                          | The annotations for OpenSearch client pod.                                                                                                                                                                                                                                                                                 |
| `opensearch.client.customLabels`                       | object  | no        | {}                                                                                                          | The custom labels for the OpenSearch client pods.                                                                                                                                                                                                                                                                          |
| `opensearch.client.priorityClassName`                  | string  | no        | ""                                                                                                          | The priority class to be used by the OpenSearch client nodes. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/). |

Where:

* `<anti_affinity_rule>` is as follows:

  ```yaml
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
      - weight: 1
        podAffinityTerm:
          topologyKey: "kubernetes.io/hostname"
          labelSelector:
            matchLabels:
              role: client
  ```

### Snapshots

| Parameter                                    | Type    | Mandatory | Default value | Description                                                                                                                                                                                                                                                                                                                                                             |
|----------------------------------------------|---------|-----------|---------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `opensearch.snapshots.enabled`               | boolean | no        | false         | Whether persistent volume claim for snapshot repository is to be created and mounted.                                                                                                                                                                                                                                                                                   |
| `opensearch.snapshots.repositoryName`        | string  | no        | snapshots     | The name of snapshot repository in OpenSearch.                                                                                                                                                                                                                                                                                                                          |
| `opensearch.snapshots.persistentVolume`      | string  | no        | ""            | The name of `RWX` persistent volume to store snapshots.                                                                                                                                                                                                                                                                                                                 |
| `opensearch.snapshots.persistentVolumeClaim` | string  | no        | ""            | The name of `RWX` persistent volume claim to store snapshots. If it is specified, OpenSearch pods use specified persistent volume claim.                                                                                                                                                                                                                                |
| `opensearch.snapshots.storageClass`          | string  | no        | ""            | The name of shared storage class to store snapshots.                                                                                                                                                                                                                                                                                                                    |
| `opensearch.snapshots.size`                  | string  | no        | 5Gi           | The size of persistent volume to store snapshots.                                                                                                                                                                                                                                                                                                                       |
| `opensearch.snapshots.s3.enabled`            | boolean | no        | false         | Whether OpenSearch backups are to be stored in S3 storage. OpenSearch supports the following S3 providers: AWS S3, MinIO. Google Cloud Storage is not supported. Other S3 providers may work, but are not covered by the OpenSearch test suite. **Note**: Parameters `snapshots.persistentVolume` and `snapshots.storageClass` are not needed if S3 storage is enabled. |
| `opensearch.snapshots.s3.sslSecretName`      | string  | no        | `""`          | This parameter specifies name of the secret with CA certificate for S3 connections. If secret not exists and parameter `opensearch.snapshots.s3.sslCert` is specified secret will be created, else boto3 certificates will be used.                                                                                                                                     |
| `opensearch.snapshots.s3.sslCert`            | string  | no        | `""`          | The root CA certificate in base64 format. It is required if pre-created secret with certificates not exists and default boto3 certificates will not be used.                                                                                                                                                                                                            |
| `opensearch.snapshots.s3.pathStyleAccess`    | boolean | no        | false         | Whether path style access to S3 storage is to be enabled. **Note**: For Minio, this parameter value must be set to `true`.                                                                                                                                                                                                                                              |
| `opensearch.snapshots.s3.url`                | string  | no        | ""            | The URL to the S3 storage.                                                                                                                                                                                                                                                                                                                                              |
| `opensearch.snapshots.s3.bucket`             | string  | no        | ""            | The existing bucket in the S3 storage.                                                                                                                                                                                                                                                                                                                                  |
| `opensearch.snapshots.s3.basePath`           | string  | no        | ""            | The base path in the S3 storage.                                                                                                                                                                                                                                                                                                                                        |
| `opensearch.snapshots.s3.region`             | string  | no        | default       | The region in the S3 storage.                                                                                                                                                                                                                                                                                                                                           |
| `opensearch.snapshots.s3.keyId`              | string  | no        | ""            | The key ID for the S3 storage.                                                                                                                                                                                                                                                                                                                                          |
| `opensearch.snapshots.s3.keySecret`          | string  | no        | ""            | The key secret for the S3 storage.                                                                                                                                                                                                                                                                                                                                      |
| `opensearch.snapshots.s3.gcs.secretName`     | string  | no        | ""            | The name of pre-created secret with JSON key to GCS bucket. The key must be created according to the [Google Cloud Prerequisites](#google-cloud) guide.                                                                                                                                                                                                                 |
| `opensearch.snapshots.s3.gcs.secretKey`      | string  | no        | ""            | The key of value with GCS JSON key inside secret.                                                                                                                                                                                                                                                                                                                       |
| `opensearch.snapshots.s3Aliases`             | list    | no        | []            | The list of S3 backup alias definitions. If empty, aliases secret is not rendered and aliases are not mounted to curator.                                                                                                                                                                                                                                               |

## Pod Scheduler

| Parameter                                | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                                 |
|------------------------------------------|---------|-----------|--------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `podScheduler.enabled`                   | boolean | no        | true                     | Whether custom Kubernetes pod scheduler pod is to be deployed to assign OpenSearch pods to nodes with `hostPath` persistent volumes. It must be enabled if `persistentVolumes` and `nodes` are specified for `master` or `data` persistence.                                                                                |
| `podScheduler.dockerImage`               | string  | no        | Calculates automatically | The docker image for Pod Scheduler.                                                                                                                                                                                                                                                                                         |
| `podScheduler.affinity`                  | object  | no        | {}                       | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                             |
| `podScheduler.nodeSelector`              | object  | no        | {}                       | The selector that defines the nodes where the Pod Scheduler pods are to be scheduled on.                                                                                                                                                                                                                                    |
| `podScheduler.resources.requests.cpu`    | string  | no        | 15m                      | The minimum number of CPUs the Pod Scheduler container should use.                                                                                                                                                                                                                                                          |
| `podScheduler.resources.requests.memory` | string  | no        | 128Mi                    | The minimum number of memory the Pod Scheduler container should use.                                                                                                                                                                                                                                                        |
| `podScheduler.resources.limits.cpu`      | string  | no        | 50m                      | The maximum number of CPUs the Pod Scheduler container should use.                                                                                                                                                                                                                                                          |
| `podScheduler.resources.limits.memory`   | string  | no        | 128Mi                    | The maximum number of memory the Pod Scheduler container should use.                                                                                                                                                                                                                                                        |
| `podScheduler.securityContext`           | object  | no        | {}                       | The pod-level security attributes and common container settings for the Pod Scheduler pods. It should be filled as `runAsUser: 1000` for non-root privileges environments.                                                                                                                                                  |
| `podScheduler.customLabels`              | object  | no        | {}                       | The custom labels for the OpenSearch scheduler pod.                                                                                                                                                                                                                                                                         |
| `podScheduler.priorityClassName`         | string  | no        | ""                       | The priority class to be used by the OpenSearch pod scheduler. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/). |

## Monitoring

| Parameter                                              | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                                                                                                                                            |
|--------------------------------------------------------|---------|-----------|--------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `monitoring.enabled`                                   | boolean | no        | true                     | Whether the installation of OpenSearch monitoring is to be enabled.                                                                                                                                                                                                                                                                                                                                                                    |
| `monitoring.dockerImage`                               | string  | no        | Calculates automatically | The docker image of OpenSearch monitoring.                                                                                                                                                                                                                                                                                                                                                                                             |
| `monitoring.imagePullPolicy`                           | string  | no        | Always                   | The image pull policy for OpenSearch monitoring container. The possible values are "Always", "IfNotPresent", or "Never".                                                                                                                                                                                                                                                                                                               |
| `monitoring.monitoringType`                            | string  | no        | prometheus               | The monitoring output is Prometheus. The value `influxdb` is accepted for compatibility and ignored. The chart always publishes Prometheus metrics.                                                                                                                                                                                                                                                                                    |
| `monitoring.installDashboard`                          | boolean | no        | true                     | Whether the installation of OpenSearch Grafana dashboard is to be enabled.                                                                                                                                                                                                                                                                                                                                                             |
| `monitoring.smDbHost`                                  | string  | no        | ""                       | Accepted for compatibility and ignored. Kept so existing values files still validate. Previously the host of the System Monitoring database.                                                                                                                                                                                                                                                                                           |
| `monitoring.smDbName`                                  | string  | no        | ""                       | Accepted for compatibility and ignored. Kept so existing values files still validate. Previously the name of the database in System Monitoring.                                                                                                                                                                                                                                                                                        |
| `monitoring.smDbUsername`                              | string  | no        | ""                       | Accepted for compatibility and ignored. Kept so existing values files still validate. Previously the name of the database user in System Monitoring.                                                                                                                                                                                                                                                                                   |
| `monitoring.smDbPassword`                              | string  | no        | ""                       | Accepted for compatibility and ignored. Kept so existing values files still validate. Previously the password of the database user in System Monitoring.                                                                                                                                                                                                                                                                               |
| `monitoring.includeIndices`                            | boolean | no        | false                    | Whether the collection of indices metrics is to be included in the Telegraf plugin.                                                                                                                                                                                                                                                                                                                                                    |
| `monitoring.slowQueries.enabled`                       | boolean | no        | false                    | Whether the slow queries metric is to be enabled. **Important**: Slow queries functionality doesn't work on AWS cloud.                                                                                                                                                                                                                                                                                                                 |
| `monitoring.slowQueries.topNumber`                     | integer | no        | 10                       | The number of slow queries that should be calculated.                                                                                                                                                                                                                                                                                                                                                                                  |
| `monitoring.slowQueries.processingIntervalMinutes`     | integer | no        | 5                        | The duration in minutes of the interval that is used to process records from `slow-log` file. If the value is set to `5` minutes and the `slow_queries_metric.py` script is performed at `2023-07-27T08:03:43` then the processing interval is `2023-07-27T07:58:43`-`2023-07-27T08:03:43` and all log records from the slow-log file that are associated with that period are to be selected to calculate the rating of slow queries. |
| `monitoring.slowQueries.minSeconds`                    | integer | no        | 5                        | The time in seconds from which a query is considered slow and is written to `slow-log` file by OpenSearch.                                                                                                                                                                                                                                                                                                                             |
| `monitoring.slowQueries.indicesPattern`                | string  | no        | *                        | The pattern with wildcards used to define OpenSearch indices to track slow queries.                                                                                                                                                                                                                                                                                                                                                    |
| `monitoring.thresholds.lagAlert`                       | integer | no        |                          | The maximum value of replication lag before a replication alert occurs. If it is not specified, the alert is not added.                                                                                                                                                                                                                                                                                                                |
| `monitoring.thresholds.slowQuerySecondsAlert`          | integer | no        | 10                       | The threshold in seconds that is used for slow query (`OpenSearchQueryIsTooSlowAlert`) alert.                                                                                                                                                                                                                                                                                                                                          |
| `monitoring.opensearchHost`                            | string  | no        | ""                       | The host address of OpenSearch. If it is not specified, the `<name>-internal` value is used, where `<name>` is the value of the `fullnameOverride` parameter.                                                                                                                                                                                                                                                                          |
| `monitoring.opensearchPort`                            | integer | no        | 9200                     | The port of OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                |
| `monitoring.opensearchExecPluginTimeout`               | string  | no        | 15s                      | The timeout for OpenSearch exec Telegraf plugin.                                                                                                                                                                                                                                                                                                                                                                                       |
| `monitoring.opensearchDbaasAdapterHost`                | string  | no        | ""                       | The host of monitored OpenSearch DBaaS adapter. If it is not specified, the `dbaas-<name>-adapter` value is used, where `<name>` is the value of the `fullnameOverride` parameter.                                                                                                                                                                                                                                                     |
| `monitoring.opensearchDbaasAdapterPort`                | integer | no        | 8080                     | The port of monitored OpenSearch DBaaS adapter.                                                                                                                                                                                                                                                                                                                                                                                        |
| `monitoring.resources.requests.cpu`                    | string  | no        | 200m                     | The minimum number of CPUs the monitoring container should use.                                                                                                                                                                                                                                                                                                                                                                        |
| `monitoring.resources.requests.memory`                 | string  | no        | 256Mi                    | The minimum amount of memory the monitoring container should use.                                                                                                                                                                                                                                                                                                                                                                      |
| `monitoring.resources.limits.cpu`                      | string  | no        | 200m                     | The maximum number of CPUs the monitoring container should use.                                                                                                                                                                                                                                                                                                                                                                        |
| `monitoring.resources.limits.memory`                   | string  | no        | 256Mi                    | The maximum amount of memory the monitoring container should use.                                                                                                                                                                                                                                                                                                                                                                      |
| `monitoring.nodeSelector`                              | object  | no        | {}                       | The selector that defines the nodes where the OpenSearch monitoring pods are to be scheduled on.                                                                                                                                                                                                                                                                                                                                       |
| `monitoring.tolerations`                               | list    | no        | []                       | The list of toleration policies for OpenSearch monitoring pod in `JSON` format.                                                                                                                                                                                                                                                                                                                                                        |
| `monitoring.affinity`                                  | object  | no        | {}                       | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                        |
| `monitoring.securityContext`                           | object  | no        | {"runAsUser": 1000}      | The pod-level security attributes and common container settings for the OpenSearch monitoring pods.                                                                                                                                                                                                                                                                                                                                    |
| `monitoring.monitoringCoreosGroup`                     | boolean | no        | false                    | Whether the `monitoringCoreosGroup` verbs are to be added to the OpenSearch service operator role.                                                                                                                                                                                                                                                                                                                                     |
| `monitoring.customLabels`                              | object  | no        | {}                       | The custom labels for the OpenSearch monitoring pod.                                                                                                                                                                                                                                                                                                                                                                                   |
| `monitoring.priorityClassName`                         | string  | no        | ""                       | The priority class to be used by the OpenSearch monitoring pods. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                                                                                                          |
| `monitoring.serviceMonitor.clusterStateScrapeInterval` | string  | no        | 60s                      | The interval between scrape metrics from the state metrics of the OpenSearch cluster endpoint.                                                                                                                                                                                                                                                                                                                                         |
| `monitoring.serviceMonitor.clusterStateScrapeTimeout`  | string  | no        | 30s                      | The timeout of scrape metrics from the state metrics of the OpenSearch cluster endpoint.                                                                                                                                                                                                                                                                                                                                               |

## OpenSearch DBaaS Adapter

| Parameter                                                       | Type    | Mandatory | Default value                                          | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
|-----------------------------------------------------------------|---------|-----------|--------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dbaasAdapter.enabled`                                          | boolean | no        | false                                                  | Whether the installation of OpenSearch DBaaS adapter is to be enabled. It provides connection with credentials with necessary grants only for indices meant for a particular microservice. The migration procedure between Elasticsearch and OpenSearch DBaaS adapter is described in [DBaaS Adapter Migration](#dbaas-adapter-migration) section.                                                                                                                                                                                                                                                              |
| `dbaasAdapter.dockerImage`                                      | string  | no        | Calculates automatically                               | The docker image of OpenSearch DBaaS adapter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.imagePullPolicy`                                  | string  | no        | Always                                                 | The image pull policy for OpenSearch DBaaS adapter container. The possible values are "Always", "IfNotPresent", or "Never".                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `dbaasAdapter.dbaasAdapterAddress`                              | string  | no        | `<protocol>://dbaas-<name>-adapter.<namespace>:<port>` | The address of OpenSearch DBaaS adapter, where aggregator should send requests.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `dbaasAdapter.dbaasUsername`                                    | string  | no        | ""                                                     | The name of the OpenSearch DBaaS adapter user, either a new user or an existing one.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `dbaasAdapter.dbaasPassword`                                    | string  | no        | ""                                                     | The password of the OpenSearch DBaaS adapter user, either a new user or an existing one.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `dbaasAdapter.apiVersion`                                       | string  | no        | v2                                                     | The version of OpenSearch DBaaS Adapter API. Selected version changes strategy of DBaaS Aggregator registration, response format and work. It would be used in case of DBaaS unavailability. Otherwise, `apiVersion` is resolved by DBaaS Aggregator `api-version` request. The possible values are `v1`, `v2`. The `v1` version allows to create users only with `admin` permissions, but the `v2` version creates 3 users with different roles (`admin`, `dml`, `readonly`) on each corresponding request. If you are upgraded OpenSearch DBaaS adapter from `v1` to `v2` version, you must not downgrade it. |
| `dbaasAdapter.dbaasAggregatorRegistrationAddress`               | string  | no        | `<protocol>://dbaas-aggregator.dbaas:<port>`           | The address of DBaaS aggregator, which should register physical database. You need to specify this only if there are more than one aggregators installed in cloud and you need to choose one, or if the adapter is not in the same cloud, where aggregator is, or if default aggregator is not installed in the default `dbaas` project.                                                                                                                                                                                                                                                                        |
| `dbaasAdapter.dbaasAggregatorPhysicalDatabaseIdentifier`        | string  | no        | <namespace>                                            | The unique ID of physical database, which OpenSearch DBaaS adapter connects to.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `dbaasAdapter.physicalDatabasesLabels`                          | object  | no        | {}                                                     | The labels for physical database that should be added to `dbaas-physical-databases-labels` config map for the further physical database registration request.                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.declarativeRegistration.operatorNamespace`        | string  | no        | `""`                                                   | The namespace where DBaaS Operator is installed. When empty, it is derived from `API_DBAAS_ADDRESS` (`<protocol>://<aggregator>.<namespace>:<port>`). It is used only if `PhysicalDatabase` CRD is available in the cluster, see [Declarative Physical Database Registration](#declarative-physical-database-registration).                                                                                                                                                                                                                                                                                     |
| `dbaasAdapter.registrationAuthUsername`                         | string  | no        | ""                                                     | The name of user for DBaaS aggregator's registration API.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `dbaasAdapter.registrationAuthPassword`                         | string  | no        | ""                                                     | The password of user for DBaaS aggregator's registration API.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.opensearchHost`                                   | string  | no        | `<name>.<namespace>`                                   | The host address of OpenSearch.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `dbaasAdapter.opensearchPort`                                   | integer | no        | 9200                                                   | The port of OpenSearch. If the OpenSearch URL does not contain port for example `https://opensearch`, the default protocol port should be specified: `80` for `http` and `443` for `https`.                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `dbaasAdapter.opensearchProtocol`                               | string  | no        | ""                                                     | The protocol of communication with the OpenSearch. The allowed values are `http`, `https`. To access to `https` OpenSearch you need to install trusted TLS certificates for DBaaS Adapter.                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `dbaasAdapter.opensearchRepo`                                   | string  | no        | snapshots                                              | The name of snapshot repository in OpenSearch. The default behavior is to create a new repository with file storage location for each backup.                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.opensearchRepoRoot`                               | string  | no        | /usr/share/opensearch                                  | The absolute path in OpenSearch file system where snapshot repositories for backups are created.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `dbaasAdapter.opensearchClusterVersion`                         | string  | no        | ""                                                     | The one of labels to set on the project, would be needed for clients to choose appropriate cluster. If not specified, empty string would be included in labels, client could not know which version is OpenSearch before requesting DBaaS to create index in it.                                                                                                                                                                                                                                                                                                                                                |
| `dbaasAdapter.qubershipOpensearchClusterVersion`                | string  | no        | ""                                                     | The one of labels to set on the project, would be needed for clients to choose appropriate cluster. If not specified, an empty string would be included in labels, and it could not be known which version is the Qubership wrapper around OpenSearch before requesting DBaaS to create index in it.                                                                                                                                                                                                                                                                                                            |
| `dbaasAdapter.tls.enabled`                                      | boolean | no        | true                                                   | Whether TLS is to be enabled for OpenSearch DBaaS adapter. This parameter is taken into account only if the `global.tls.enabled` parameter is set to `true`.                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `dbaasAdapter.tls.certificates.crt`                             | string  | no        | ""                                                     | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                      |
| `dbaasAdapter.tls.certificates.key`                             | string  | no        | ""                                                     | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                                      |
| `dbaasAdapter.tls.certificates.ca`                              | string  | no        | ""                                                     | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                                              |
| `dbaasAdapter.tls.secretName`                                   | string  | no        | ""                                                     | The name of the secret that contains TLS certificates. It is required if TLS for OpenSearch DBaaS adapter is enabled and certificates generation is disabled.                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.tls.subjectAlternativeName.additionalDnsNames`    | list    | no        | []                                                     | The list of additional DNS names to be added to the `Subject Alternative Name` field of TLS certificate for OpenSearch DBaaS adapter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `dbaasAdapter.tls.subjectAlternativeName.additionalIpAddresses` | list    | no        | []                                                     | The list of additional IP addresses to be added to the `Subject Alternative Name` field of TLS certificate for OpenSearch DBaaS adapter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `dbaasAdapter.resources.requests.cpu`                           | string  | no        | 200m                                                   | The minimum number of CPUs the DBaaS adapter container should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `dbaasAdapter.resources.requests.memory`                        | string  | no        | 32Mi                                                   | The minimum amount of memory the DBaaS adapter container should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `dbaasAdapter.resources.limits.cpu`                             | string  | no        | 200m                                                   | The maximum number of CPUs the DBaaS adapter container should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `dbaasAdapter.resources.limits.memory`                          | string  | no        | 32Mi                                                   | The maximum amount of memory the DBaaS adapter container can use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `dbaasAdapter.nodeSelector`                                     | object  | no        | {}                                                     | The selector that defines the nodes where the OpenSearch DBaaS adapter pods are scheduled on.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `dbaasAdapter.tolerations`                                      | list    | no        | []                                                     | The list of toleration policies for OpenSearch DBaaS adapter pod in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `dbaasAdapter.affinity`                                         | object  | no        | {}                                                     | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `dbaasAdapter.securityContext`                                  | object  | no        | {"runAsUser": 1000}                                    | The pod-level security attributes and common container settings for OpenSearch DBaaS adapter pod.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `dbaasAdapter.customLabels`                                     | object  | no        | {}                                                     | The custom labels for the OpenSearch DBaaS adapter pod.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `dbaasAdapter.priorityClassName`                                | string  | no        | ""                                                     | The priority class to be used by the OpenSearch DBaaS adapter pods. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                                                                                                                                                                                                                                                                                |
| `dbaasAdapter.registrationEnabled`                              | boolean | no        | false                                                  | Using the registrationEnabled parameter we can determine whether registration is enabled                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `dbaasAdapter.prefixUniqueEnabled`                              | boolean | no        | true                                                   | Using the prefixUniqueEnabled parameter we can determine whether resource prefix intersection validation is enabled                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |

Where:

* `<protocol>` is the `http` or `https` protocol depending on `dbaasAdapter.tls.enabled` parameter.
* `<name>` is the value of the `fullnameOverride` parameter.
* `<namespace>` is the current namespace.
* `<port>` is the `8080` or `8443` port depending on `dbaasAdapter.tls.enabled` parameter.

## Curator

| Parameter                                                  | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
|------------------------------------------------------------|---------|-----------|--------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `curator.enabled`                                          | boolean | no        | false                    | Whether the installation of OpenSearch curator is to be enabled.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `curator.dockerImage`                                      | string  | no        | Calculates automatically | The docker image of OpenSearch curator.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `curator.dockerIndicesCleanerImage`                        | string  | no        | Calculates automatically | The docker image of OpenSearch indices cleaner.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `curator.imagePullPolicy`                                  | string  | no        | Always                   | The image pull policy for OpenSearch curator container. The possible values are "Always", "IfNotPresent", or "Never".                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `curator.opensearchHost`                                   | string  | no        | `<name>-internal:9200`   | The host address of OpenSearch, including the port.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `curator.snapshotRepositoryName`                           | string  | no        | snapshots                | The name of snapshot repository in the OpenSearch. This parameter determines **logical** name of folder where OpenSearch stores snapshots. This parameter is necessary for OpenSearch internal process to make snapshots. Do not use slash symbol `/` in this name. Note that the value of this parameter must be the same as the value of the similar parameter for OpenSearch.                                                                                                                                                                                                |
| `curator.backupSchedule`                                   | string  | no        | "0 0 * * *"              | The schedule time in cron format (value must be within quotes). The value `0 0 * * *` means that snapshots are created everyday at 0:00.                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `curator.evictionPolicy`                                   | string  | no        | "0/1d,7d/delete"         | The eviction policy for snapshots. It is a comma-separated string of policies written as `$start_time/$interval`. This policy splits all backups older than `$start_time` to numerous time intervals `$interval` time long. Then it deletes all backups in every interval except the newest one. For example, `1d/7d` policy means "take all backups older then one day, split them in groups by 7-days interval, and leave only the newest". If this parameter is empty, the default eviction policy (`"0/1d,7d/delete"`) defined in OpenSearch Curator configuration is used. |
| `curator.username`                                         | string  | no        | ""                       | The name of the OpenSearch Curator API user. This parameter enables OpenSearch Curator authentication. If the parameter is empty, OpenSearch Curator is deployed with disabled authentication.                                                                                                                                                                                                                                                                                                                                                                                  |
| `curator.password`                                         | string  | no        | ""                       | The password of the OpenSearch Curator API user. This parameter enables OpenSearch Curator authentication. If the parameter is empty, OpenSearch Curator is deployed with disabled authentication.                                                                                                                                                                                                                                                                                                                                                                              |
| `curator.tls.enabled`                                      | boolean | no        | true                     | Whether TLS is to be enabled for OpenSearch Curator. This parameter is taken into account only if `global.tls.enabled` parameter is set to `true`. For more information about TLS, refer to the [TLS Encryption](/docs/public/tls.md) section.                                                                                                                                                                                                                                                                                                                                  |
| `curator.tls.certificates.crt`                             | string  | no        | ""                       | The certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                      |
| `curator.tls.certificates.key`                             | string  | no        | ""                       | The private key in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                                      |
| `curator.tls.certificates.ca`                              | string  | no        | ""                       | The root CA certificate in base64 format. It is required if `global.tls.enabled` parameter is set to `true`, `global.tls.generateCerts.certProvider` parameter is set to `dev` and `global.tls.generateCerts.enabled` parameter is set to `false`.                                                                                                                                                                                                                                                                                                                              |
| `curator.tls.secretName`                                   | string  | no        | ""                       | The name of the secret that contains TLS certificates of OpenSearch Curator. It is required if TLS for OpenSearch Curator is enabled and certificates generation is disabled.                                                                                                                                                                                                                                                                                                                                                                                                   |
| `curator.tls.subjectAlternativeName.additionalDnsNames`    | list    | no        | []                       | The list of additional DNS names to be added to the `Subject Alternative Name` field of OpenSearch Curator TLS certificate.                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `curator.tls.subjectAlternativeName.additionalIpAddresses` | list    | no        | []                       | The list of additional IP addresses to be added to the `Subject Alternative Name` field of OpenSearch Curator TLS certificate.                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `curator.indicesCleanerSchedulerUnit`                      | string  | no        | days                     | The scheduler unit which specifies measure for value in `curator.indicesCleanerSchedulerUnitCount` parameter. The possible values are `day`, `days`, `friday`, `hour`, `hours`, `minute`, `minutes`, `monday`, `saturday`, `second`, `seconds`, `should_run`, `sunday`, `thursday`, `tuesday`, `wednesday`, `week`, `weeks`.                                                                                                                                                                                                                                                    |
| `curator.indicesCleanerSchedulerUnitCount`                 | string  | no        | 1                        | The count value for `curator.indicesCleanerSchedulerUnit` parameter. It can be number (`2`) of units specified in `curator.indicesCleanerSchedulerUnit` parameter or particular time (`18:57`) to execute script. For example, `18:51` and `day` in `curator.indicesCleanerSchedulerUnit` parameter mean that cleaner script will be executed every day at `18:51` for current time zone.                                                                                                                                                                                       |
| `curator.indicesCleanerConfigurationKey`                   | string  | no        | patterns_to_delete       | The key for YAML key-value pair in `opensearch-indices-cleaner-configuration` config map. The value for this pair should be list of `configuration items`. If you change this key in the config map, you should change it in the OpenSearch Curator deployment config.                                                                                                                                                                                                                                                                                                          |
| `curator.indicesCleanerConfiguration`                      | list    | no        | []                       | The list of YAML key-value pair configurations in `opensearch-indices-cleaner-configuration` config map. The parameter should represent a list of `configuration items`.                                                                                                                                                                                                                                                                                                                                                                                                        |
| `curator.resources.requests.cpu`                           | string  | no        | 200m                     | The minimum number of CPUs the curator and indices cleaner containers should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `curator.resources.requests.memory`                        | string  | no        | 256Mi                    | The minimum amount of memory the curator and indices cleaner containers should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `curator.resources.limits.cpu`                             | string  | no        | 200m                     | The maximum number of CPUs the curator and indices cleaner containers should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `curator.resources.limits.memory`                          | string  | no        | 256Mi                    | The maximum amount of memory the curator and indices cleaner containers should use.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `curator.nodeSelector`                                     | object  | no        | {}                       | The selector that defines the nodes where the OpenSearch curator pods are scheduled on.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `curator.tolerations`                                      | list    | no        | []                       | The list of toleration policies for OpenSearch curator pod  in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `curator.affinity`                                         | object  | no        | {}                       | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `curator.securityContext`                                  | object  | no        | {}                       | The pod-level security attributes and common container settings for OpenSearch curator pod. For example, `fsGroup: 1000`.                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `curator.customLabels`                                     | object  | no        | {}                       | The custom labels for the OpenSearch curator pod.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `curator.priorityClassName`                                | string  | no        | ""                       | The priority class to be used by the OpenSearch Curator pods. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                                                                                                                                                                                                                                                      |
| `curator.storage.storageClass`                             | string  | no        | ""                       | The storage class name for the curator snapshot PVC. If empty, the value of `opensearch.master.persistence.storageClass` is used as a fallback. At least one of these two parameters must be specified when `curator.enabled` is `true`.                                                                                                                                                                                                                                                                                                                                        |
| `curator.storage.size`                                     | string  | no        | 1Gi                      | The size of the persistent volume for OpenSearch Curator snapshot storage.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `curator.storage.persistentVolumeClaim`                    | string  | no        | ""                       | The name of an existing persistent volume claim to use for curator snapshot storage. If empty, a new PVC named `pvc-<name>-curator` is created automatically.                                                                                                                                                                                                                                                                                                                                                                                                                   |

Where:

* `<name>` is the value of the `fullnameOverride` parameter.

## Status Provisioner

| Parameter                                     | Type    | Mandatory | Default value            | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
|-----------------------------------------------|---------|-----------|--------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `statusProvisioner.enabled`                   | boolean | no        | true                     | This parameter enables the Status Provisioner. WARNING: if you use deploy job for delivering OpenSearch, then don't disable this parameter, because it leds to job fail.                                                                                                                                                                                                                                                                                                    |
| `statusProvisioner.dockerImage`               | string  | no        | Calculates automatically | The image for Deployment Status Provisioner pod.                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `statusProvisioner.cleanupEnabled`            | boolean | no        |                          | Whether forced cleanup of previous Status Provisioner job is enabled. If the parameter is set to `false` and Kubernetes version is less than `1.21`, then the previous Status Provisioner job must be manually removed before deployment. If the parameter is not defined, then its value is calculated automatically according to the following rules: `false` if Kubernetes version is greater than or equal to `1.21`, `true` if Kubernetes version is less than `1.21`. |
| `statusProvisioner.lifetimeAfterCompletion`   | integer | no        | 600                      | The number of seconds that the job remains alive after its completion. This functionality works only since `1.21` Kubernetes version.                                                                                                                                                                                                                                                                                                                                       |
| `statusProvisioner.podReadinessTimeout`       | integer | no        | 800                      | The timeout in seconds that the job waits for the monitored resources to be ready or completed.                                                                                                                                                                                                                                                                                                                                                                             |
| `statusProvisioner.crProcessingTimeout`       | integer | no        | 600                      | The timeout in seconds that the job waits for each of the monitored custom resources to have `successful` or `failed` status.                                                                                                                                                                                                                                                                                                                                               |
| `statusProvisioner.integrationTestsTimeout`   | integer | no        | 300                      | The timeout in seconds that the job waits for the integration tests to complete.                                                                                                                                                                                                                                                                                                                                                                                            |
| `statusProvisioner.resources.requests.cpu`    | string  | no        | 50m                      | The minimum number of CPUs the container should use.                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `statusProvisioner.resources.requests.memory` | string  | no        | 50Mi                     | The minimum amount of memory the container should use.                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `statusProvisioner.resources.limits.cpu`      | string  | no        | 100m                     | The maximum number of CPUs the container should use.                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `statusProvisioner.resources.limits.memory`   | string  | no        | 100Mi                    | The maximum amount of memory the container should use.                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `statusProvisioner.customLabels`              | object  | no        | {}                       | The custom labels for the Status Provisioner pod.                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `statusProvisioner.securityContext`           | object  | no        | {}                       | The pod-level security attributes and common container settings for the Status Provisioner pod. The parameter is empty by default.                                                                                                                                                                                                                                                                                                                                          |

## Update Resources

| Parameter                                      | Type   | Mandatory | Default value | Description                                                                                   |
|------------------------------------------------|--------|-----------|---------------|-----------------------------------------------------------------------------------------------|
| `updateResourcesJob.resources.requests.cpu`    | string | no        | 75m           | The minimum number of CPUs the update resources container should use.                         |
| `updateResourcesJob.resources.requests.memory` | string | no        | 75Mi          | The minimum amount of memory the update resources container should use.                       |
| `updateResourcesJob.resources.limits.cpu`      | string | no        | 150m          | The maximum number of CPUs the update resources container should use.                         |
| `updateResourcesJob.resources.limits.memory`   | string | no        | 150Mi         | The maximum amount of memory the update resources container should use.                       |
| `updateResourcesJob.securityContext`           | object | no        | {}            | The pod-level security attributes and common container settings for the Update Resources pod. |

## Resource Migration

| Parameter                                      | Type    | Mandatory | Default value | Description                                                                                                                |
|------------------------------------------------|---------|-----------|---------------|----------------------------------------------------------------------------------------------------------------------------|
| `resourceMigration.enabled`                    | boolean | no        | true          | Enables the resource migration pre-install and pre-upgrade hook job.                                                       |
| `resourceMigration.resources.requests.cpu`     | string  | no        | 20m           | The minimum number of CPUs the resource migration container should use.                                                    |
| `resourceMigration.resources.requests.memory`  | string  | no        | 64Mi          | The minimum amount of memory the resource migration container should use.                                                  |
| `resourceMigration.resources.limits.cpu`       | string  | no        | 100m          | The maximum number of CPUs the resource migration container should use.                                                    |
| `resourceMigration.resources.limits.memory`    | string  | no        | 256Mi         | The maximum amount of memory the resource migration container should use.                                                  |
| `resourceMigration.imagePullPolicy`            | string  | no        | IfNotPresent  | The image pull policy for the resource migration container.                                                                |
| `resourceMigration.runAsNonRoot`               | boolean | no        | true          | If `true`, applies restricted security context (non-root, read-only filesystem, drops all capabilities) to the job pod.    |

## Group Migration

| Parameter                                  | Type    | Mandatory | Default value                                    | Description                                                                                                                                                                   |
|--------------------------------------------|---------|-----------|--------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `groupMigration.enabled`                   | boolean | no        | true                                             | Enables the owner reference migration `pre-install`/`pre-upgrade` hook job.                                                                                                   |
| `groupMigration.oldGroupPrefix`            | string  | no        | qubership.org/                                   | The old API group prefix. Owner references whose `apiVersion` starts with this value are removed from the processed resources.                                                |
| `groupMigration.labelSelector`             | string  | no        | ""                                               | The optional label selector that limits the resources processed by the job, for example `app.kubernetes.io/part-of=app-name`. When empty, all target resources are processed. |
| `groupMigration.resources.requests.cpu`    | string  | no        | 20m                                              | The minimum number of CPUs the group migration container should use.                                                                                                          |
| `groupMigration.resources.requests.memory` | string  | no        | 64Mi                                             | The minimum amount of memory the group migration container should use.                                                                                                        |
| `groupMigration.resources.limits.cpu`      | string  | no        | 100m                                             | The maximum number of CPUs the group migration container should use.                                                                                                          |
| `groupMigration.resources.limits.memory`   | string  | no        | 256Mi                                            | The maximum amount of memory the group migration container should use.                                                                                                        |
| `groupMigration.image`                     | string  | no        | ghcr.io/netcracker/qubership-docker-kubectl:main | The image used by the group migration job.                                                                                                                                    |
| `groupMigration.imagePullPolicy`           | string  | no        | Always                                           | The image pull policy for the group migration container.                                                                                                                      |
| `groupMigration.runAsNonRoot`              | boolean | no        | true                                             | If `true`, applies restricted security context (non-root, read-only filesystem, drops all capabilities) to the job pod.                                                       |

## Migration

| Parameter                             | Type    | Mandatory | Default value | Description                                                                                         |
|---------------------------------------|---------|-----------|---------------|-----------------------------------------------------------------------------------------------------|
| `migration.enabled`                   | boolean | no        | false         | Enables the migration `pre-upgrade` job to migrate 1.x indices before or during the upgrade to 3.x. |
| `migration.args`                      | list    | no        | []            | The list of flags passed to the migration tool.                                                     |
| `migration.resources.requests.cpu`    | string  | no        | 100m          | The minimum number of CPUs the migration container should use.                                      |
| `migration.resources.requests.memory` | string  | no        | 256Mi         | The minimum amount of memory the migration container should use.                                    |
| `migration.resources.limits.cpu`      | string  | no        | 500m          | The maximum number of CPUs the migration container should use.                                      |
| `migration.resources.limits.memory`   | string  | no        | 512Mi         | The maximum amount of memory the migration container should use.                                    |

## Integration Tests

| Parameter                                           | Type    | Mandatory | Default value              | Description                                                                                                                                                                                                                                                                                                                                                |
|-----------------------------------------------------|---------|-----------|----------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `integrationTests.enabled`                          | boolean | no        | false                      | Whether the installation of OpenSearch integration tests is to be enabled.                                                                                                                                                                                                                                                                                 |
| `integrationTests.dockerImage`                      | string  | no        | Calculates automatically   | The docker image of OpenSearch integration tests.                                                                                                                                                                                                                                                                                                          |
| `integrationTests.statusWritingEnabled`             | boolean | no        | true                       | Whether the status of OpenSearch integration tests execution is to be written to deployment.                                                                                                                                                                                                                                                               |
| `integrationTests.isShortStatusMessage`             | boolean | no        | true                       | Whether the status message is to contain only first line of `result.txt` file. The parameter makes sense only if `statusWritingEnabled` parameter is set to `true`.                                                                                                                                                                                        |
| `integrationTests.secrets.idp.username`             | string  | no        | ""                         | The name of the user for Identity Provider. This parameter must be specified if you want to run integration tests with `authentication` tag.                                                                                                                                                                                                               |
| `integrationTests.secrets.idp.password`             | string  | no        | ""                         | The password of the user for Identity Provider. This parameter must be specified if you want to run integration tests with `authentication` tag.                                                                                                                                                                                                           |
| `integrationTests.secrets.idp.registrationToken`    | string  | no        | ""                         | The registration token for Identity Provider. This parameter must be specified if you want to run integration tests with `authentication` tag.                                                                                                                                                                                                             |
| `integrationTests.secrets.prometheus.user`          | string  | no        | ""                         | The username for authentication on Prometheus/VictoriaMetrics secured endpoints.                                                                                                                                                                                                                                                                           |
| `integrationTests.secrets.prometheus.password`      | string  | no        | ""                         | The password for authentication on Prometheus/VictoriaMetrics secured endpoints.                                                                                                                                                                                                                                                                           |
| `integrationTests.tags`                             | string  | no        | smoke                      | The tags combined with `AND`, `OR` and `NOT` operators that select test cases to run. For more information about the available tags, refer to the [Tags Description](#tags-description) section.                                                                                                                                                           |
| `integrationTests.opensearchPort`                   | integer | no        | 9200                       | The port of the OpenSearch.                                                                                                                                                                                                                                                                                                                                |
| `integrationTests.opensearchDbaasAdapterPort`       | integer | no        | 8080                       | The port of the DBaaS OpenSearch adapter. The allowed values are `8080` and `8443`. Use `8443` if TLS for Opensearch DBaaS Adapter is enabled.                                                                                                                                                                                                             |
| `integrationTests.identityProviderUrl`              | string  | no        | ""                         | The URL of Identity Provider. This parameter must be specified if you want to run integration tests with `authentication` tag.                                                                                                                                                                                                                             |
| `integrationTests.prometheusUrl`                    | string  | no        | ""                         | The URL (with schema and port) to Prometheus. For example, `http://prometheus.cloud.openshift.sdntest.example.com:80`. This parameter must be specified if you want to run integration tests with `prometheus` tag. **Note:** This parameter could be used as VictoriaMetrics URL instead of Prometheus. For example, `http://vmauth-k8s.monitoring:8427`. |
| `integrationTests.resources.requests.cpu`           | string  | no        | 200m                       | The minimum number of CPUs the container should use.                                                                                                                                                                                                                                                                                                       |
| `integrationTests.resources.requests.memory`        | string  | no        | 256Mi                      | The minimum amount of memory the container should use.                                                                                                                                                                                                                                                                                                     |
| `integrationTests.resources.limits.cpu`             | string  | no        | 400m                       | The maximum number of CPUs the container should use.                                                                                                                                                                                                                                                                                                       |
| `integrationTests.resources.limits.memory`          | string  | no        | 256Mi                      | The maximum amount of memory the container should use.                                                                                                                                                                                                                                                                                                     |
| `integrationTests.affinity`                         | object  | no        | {}                         | The affinity scheduling rules in `JSON` format.                                                                                                                                                                                                                                                                                                            |
| `integrationTests.customLabels`                     | object  | no        | {}                         | The custom labels for the OpenSearch integration tests pod.                                                                                                                                                                                                                                                                                                |
| `integrationTests.securityContext`                  | object  | no        | {}                         | The pod-level security attributes and common container settings for the OpenSearch integration tests pod.                                                                                                                                                                                                                                                  |
| `integrationTests.priorityClassName`                | string  | no        | ""                         | The priority class to be used by the OpenSearch integration tests pods. You should create the priority class beforehand. For more information about this feature, refer to [https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/](https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/).                       |
| `integrationTests.atpReport.enabled`                | boolean | no        | false                      | Opt-in for ATP report upload. When `false`, ATP S3-related environment variables are not passed to the pod.                                                                                                                                                                                                                                                |
| `integrationTests.atpReport.atpStorage.provider`    | string  | no        | aws                        | S3 provider type for ATP Storage (for example `aws`, `minio`, `s3`). Used for S3-compatible upload of integration test results.                                                                                                                                                                                                                            |
| `integrationTests.atpReport.atpStorage.serverUrl`   | string  | no        | `https://s3.amazonaws.com` | S3 API endpoint URL (for example `https://s3.amazonaws.com` or `https://minio.example.com`).                                                                                                                                                                                                                                                               |
| `integrationTests.atpReport.atpStorage.serverUiUrl` | string  | no        | ""                         | Optional S3 storage UI URL.                                                                                                                                                                                                                                                                                                                                |
| `integrationTests.atpReport.atpStorage.bucket`      | string  | no        | ""                         | S3 bucket name. If empty, S3 integration is typically disabled in the shared test scripts flow.                                                                                                                                                                                                                                                            |
| `integrationTests.atpReport.atpStorage.region`      | string  | no        | us-east-1                  | S3 region (for example for AWS).                                                                                                                                                                                                                                                                                                                           |
| `integrationTests.atpReport.atpStorage.username`    | string  | no        | ""                         | S3 access key. Sensitive; may be stored in a Kubernetes Secret when report upload is enabled.                                                                                                                                                                                                                                                              |
| `integrationTests.atpReport.atpStorage.password`    | string  | no        | ""                         | S3 secret key. Sensitive; may be stored in a Kubernetes Secret when report upload is enabled.                                                                                                                                                                                                                                                              |
| `integrationTests.atpReportViewUiUrl`               | string  | no        | ""                         | Optional base URL for viewing Allure reports.                                                                                                                                                                                                                                                                                                              |
| `integrationTests.environmentName`                  | string  | no        | opensearch                 | Environment label for organizing result paths in S3.                                                                                                                                                                                                                                                                                                       |
| `integrationTests.enableJiraIntegration`            | boolean | no        | false                      | Enable Jira integration (writes to marker file for external processing).                                                                                                                                                                                                                                                                                   |
| `integrationTests.monitoredImages`                  | string  | no        | ""                         | Override `MONITORED_IMAGES` for `opensearch_images` test. Format: `type name containerName registry:port/image:tag, ...`.                                                                                                                                                                                                                                  |

### Tags Description

This section contains information about integration test tags that can be used in order to test OpenSearch service. You can use the following tags:

* `smoke` tag runs all tests connected to the smoke scenario:
  * `index` tag runs all tests connected to OpenSearch index scenarios:
    * `create_index` tag runs `Create Index` test.
    * `get_index` tag runs `Get Index` test.
    * `delete_index` tag runs `Delete Index` test.
  * `document` tag runs all tests connected to document scenarios:
    * `create_document` tag runs `Create Document` test.
    * `search_document` tag runs `Search Document` test.
    * `update_document` tag runs `Update Document` test.
    * `delete_document` tag tuns `Delete Document` test.
* `authentication` tag runs all tests connected to authentication scenarios:
  * `basic_authentication`  tag runs all tests connected to basic authentication scenarios.
  * `oauth` tag runs all tests connected to OAUTH scenarios.
* `regression` tag runs all tests connected to regression scenarios.
* `opensearch` tag runs all tests connected to OpenSearch scenarios:
  * `backup` tag runs all tests connected to the backup scenarios except `Full Backup And Restore` test:
    * `Full Backup And Restore` and `Full Backup And Restore On S3 Storage` tests are performed when full_backup tag is specified explicitly.
    * `full_backup_s3` tag runs `Full Backup And Restore On S3 Storage` test.
    * `find_backup` tag runs `Find Backup By Timestamp` test.
    * `granular_backup` tag runs all tests connected to the granular backup scenarios:
      * `granular_backup_s3` tag runs `Granular Backup` And `Restore On S3 Storage` test.
      * `backup_s3` tag runs `Granular Backup And Restore On S3 Storage` and `Full Backup And Restore On S3 Storage` test.
      * `restore` tag runs `Granular Backup And Restore` test.
      * `restore_by_timestamp` tag runs `Granular Backup And Restore By Timestamp` test.
      * `backup_databases` tag runs all tests connected to the backup of OpenSearch resources as database:
        * `restore_with_alias` tag runs `Granular Backup And Restore With Alias` test.
        * `restore_with_template` tag runs `Granular Backup And Restore With Template` test.
        * `restore_with_component_templates` tag runs `Granular Backup And Restore With Component Templates` test.
        * `restore_with_obsolete_template` tag runs `Granular Backup And Restore With Obsolete Template` test.
        * `restore_with_alias_and_template` tag runs `Granular Backup And Restore With Template And Alias` test.
        * `restore_with_rename` tag runs `Granular Backup And Renaming Restore` test.
        * `restore_with_rename_after_data_deletion` tag runs `Granular Backup And Renaming Restore With Manual Data Deletion` test.
        * `restore_with_partial_rename` tag runs `Granular Backup And Partial Renaming Restore` test.
        * `restore_with_cleanup` tag runs `Granular Backup And Restore With Cleanup` test.
        * `restore_with_rename_and_cleanup` tag runs `Granular Backup And Renaming Restore With Cleanup` test.
    * `backup_deletion` tag runs `Delete Backup By ID` test.
    * `unauthorized_access` tag runs `Unauthorized Access` test.
  * `prometheus` tag runs all tests connected to Prometheus scenarios:
    * `opensearch_prometheus_alert` tag runs all tests connected to Prometheus alerts scenarios:
      * `opensearch_is_degraded_alert` tag runs `OpenSearch Is Degraded Alert` test.
      * `opensearch_is_down_alert` tag runs `OpenSearch Is Down Alert` test.
    * `slow_query` tag runs `Produce Slow Query Metric` test.
* `dbaas` tag runs all tests connected to DBaaS adapter scenarios:
  * `dbaas_backup` tag runs all tests connected to DBaaS adapter backup scenarios:
    * `dbaas_create_backup` tag runs `Create Backup By Dbaas Adapter` test.
    * `dbaas_delete_backup` tag runs `Delete Backup By Dbaas Adapter` test.
    * `dbaas_restore_backup` tag runs `Restore Backup By Dbaas Adapter` test.
  * `dbaas_opensearch` tag runs all tests connected to DBaaS adapter and OpenSearch scenarios:
    * `dbaas_index` tag runs all tests connected to DBaaS adapter index scenarios with specific DBaaS adapter API (`v1`):
      * `dbaas_create_index` tag runs `Create Index By Dbaas Adapter` test.
      * `dbaas_delete_index` tag runs `Delete Index By Dbaas Adapter` test.
      * `dbaas_create_index_and_write_data` tag runs `Create Index By Dbaas Adapter And Write Data` test.
      * `dbaas_create_index_with_user_and_write_data` tag runs `Create Index With User By Dbaas Adapter And Write Data` test.
    * `dbaas_resource_prefix` tag runs all tests connected to DBaaS adapter resource prefix scenarios with specific DBaaS adapter API:
      * `dbaas_create_resource_prefix` tag runs `Create Database Resource Prefix` test with DBaaS adapter `v1` API.
      * `dbaas_create_resource_prefix_with_metadata` tag runs `Create Database Resource Prefix With Metadata` test with DBaaS adapter `v1` API.
      * `dbaas_resource_prefix_authorization` tag runs `Database Resource Prefix Authorization` test with DBaaS adapter `v1` API.
      * `dbaas_delete_resource_prefix` tag runs `Delete Database Resource Prefix` test with DBaaS adapter `v1` API.
      * `dbaas_create_resource_prefix_for_multiple_users` tag runs `Create Database Resource Prefix for Multiple Users` test with DBaaS adapter `v2` API.
      * `dbaas_create_resource_prefix_with_metadata_for_multiple_users` tag runs `Create Database Resource Prefix With Metadata for Multiple Users` test with DBaaS adapter `v2` API.
      * `dbaas_create_with_custom_resource_prefix_for_multiple_users` tag runs `Create Database With Custom Resource Prefix for Multiple Users` test with DBaaS adapter `v2` API.
      * `dbaas_change_password_for_dml_user` tag runs `Change Password for DML User` test with DBaaS adapter `v2` API.
      * `dbaas_delete_resource_prefix_for_multiple_users` tag runs `Delete Database Resource Prefix for Multiple Users` test with DBaaS adapter `v2` API.
    * `dbaas_recovery` tag runs tests connected to recovery users in OpenSearch via DBaaS adapter:
      * `dbaas_recover_users` tag runs `Recover Users In OpenSearch` test with DBaaS adapter `v2` API.
    * `dbaas_ism` tag runs all tests connected to OpenSearch ISM API usage scenarios via DBaaS adapter:
      * `dbaas_ism_policy_crud` tag runs `Policy CRUD` test with DBaaS adapter `v2` API.
      * `dbaas_ism_unallowed_policy_crud` tag runs `Policy CRUD With Unallowed Resource Prefix` test with DBaaS adapter `v2` API.
      * `dbaas_ism_index_crud` tag runs `Managed Index CRUD` test with DBaaS adapter `v2` API.
      * `dbaas_ism_unallowed_index_crud` tag runs `Managed Index CRUD With Unallowed Resource Prefix` test with DBaaS adapter `v2` API.
      * `dbaas_ism_rollover_and_delete` tag runs `Roll Over And Delete` test with DBaaS adapter `v2` API.
      * `dbaas_ism_rollover_and_delete_with_template` tag runs `Roll Over And Delete Index With ISM Template` test with DBaaS adapter `v2` API.
    * `dbaas_v1` tag runs all tests connected to DBaaS adapter v1 scenarios.
    * `dbaas_v2` tag runs all tests connected to DBaaS adapter v2 scenarios.
* `ha` tag runs all tests connected to HA scenarios:
  * `opensearch_ha` tag runs all tests connected to OpenSearch HA scenarios:
    * `ha_elected_master_is_crashed` tag runs `Elected Master Is Crashed` test.
    * `ha_data_files_corrupted_on_primary_shard` tag runs `Data Files Corrupted On Primary Shard` test.
    * `ha_data_files_corrupted_on_replica_shard` tag runs `Data Files Corrupted On Replica Shard` test.
* `opensearch_images` tag runs `Test Hardcoded Images` test.

# Installation

## Before You Begin

* Make sure the environment corresponds the requirements in the [Prerequisites](#prerequisites) section.
* Make sure you review the [Upgrade](#upgrade) section.
* Before doing major upgrade, it is recommended to make a backup.
* Check if the application is already installed and find its previous deployments' parameters to make changes.

### Helm

To deploy via Helm you need to prepare YAML file with custom deploy parameters and run the following
command in [OpenSearch Chart](/operator/charts/helm/opensearch-service):

```bash
helm install [release-name] ./ -f [parameters-yaml] -n [namespace]
```

If you need to use resource profile then you can use the following command:

```bash
helm install [release-name] ./ -f ./resource-profiles/[profile-name-yaml] -f [parameters-yaml] -n [namespace]
```

**Warning**: pure Helm deployment does not support the automatic CRD upgrade procedure, so you need to perform it manually.

```bash
kubectl replace -f ./crds/crd.yaml
```

## On-Prem Examples

### HA Scheme

The minimal template for HA scheme is as follows:

```yaml
dashboards:
  enabled: true
  ingress:
    enabled: true
    hosts:
      - host: dashboards-{namespace}.{url_to_kubernetes}
        paths:
          - path: /
opensearch:
  securityConfig:
    enabled: true
    authc:
      basic:
        username: admin
        password: admin
  securityContextCustom:
    fsGroup: 1000
  master:
    enabled: true
    replicas: 3
    persistence:
      enabled: true
      storageClass: {applicable_to_env_storage_class}
      size: 5Gi
    resources:
      limits:
        cpu: 500m
        memory: 2Gi
      requests:
        cpu: 200m
        memory: 2Gi
    javaOpts: "-Xms1024m -Xmx1024m"
  client:
    enabled: true
    ingress:
      enabled: true
      hosts:
        - opensearch-{namespace}.{url_to_kubernetes}
  snapshots:
    enabled: true
    repositoryName: "snapshots"
    storageClass: {applicable_to_env_rwx_storage_class}
    size: 5Gi
monitoring:
  enabled: true
dbaasAdapter:
  enabled: true
  dbaasUsername: dbaas-adapter
  dbaasPassword: dbaas-adapter
  registrationAuthUsername: {dbaas_aggregator_username}
  registrationAuthPassword: {dbaas_aggregator_password}
curator:
  enabled: true
  username: "admin"
  password: "admin"
  securityContext:
    runAsUser: 1000
integrationTests:
  enabled: false
ESCAPE_SEQUENCE: true
```

### DR Scheme

Refer to the [OpenSearch Disaster Recovery](/docs/public/disaster-recovery.md) section in the *Cloud Platform Disaster Recovery Guide*.

## Google Cloud Examples

### HA Scheme

<details>
<summary>Click to expand YAML</summary>

```yaml
dashboards:
  enabled: true
  ingress:
    enabled: true
    hosts:
      - host: dashboards-{namespace}.{url_to_kubernetes}
        paths:
          - path: /
opensearch:
  securityConfig:
    enabled: true
    authc:
      basic:
        username: admin
        password: admin
  securityContextCustom:
    fsGroup: 1000
  master:
    enabled: true
    replicas: 3
    persistence:
      enabled: true
      storageClass: {applicable_to_env_storage_class}
      size: 5Gi
    resources:
      limits:
        cpu: 500m
        memory: 2Gi
      requests:
        cpu: 200m
        memory: 2Gi
    javaOpts: "-Xms1024m -Xmx1024m"
  client:
    enabled: true
    ingress:
      enabled: true
      hosts:
        - opensearch-{namespace}.{url_to_kubernetes}
  snapshots:
    enabled: true
    repositoryName: "snapshots"
    s3:
      enabled: true
      url: "https://storage.googleapis.com"
      bucket: {google_cloud_storage_bucket}
      gcs:
        secretName: {google_cloud_storage_secret_name}
        secretKey: {google_cloud_storage_secret_key}
monitoring:
  enabled: true
dbaasAdapter:
  enabled: true
  dbaasUsername: dbaas-adapter
  dbaasPassword: dbaas-adapter
  registrationAuthUsername: {dbaas_aggregator_username}
  registrationAuthPassword: {dbaas_aggregator_password}
curator:
  enabled: true
  username: "admin"
  password: "admin"
  securityContext:
    runAsUser: 1000
integrationTests:
  enabled: false
ESCAPE_SEQUENCE: true
```

</details>

### DR Scheme

Refer to Google Kubernetes Engine in the [OpenSearch Disaster Recovery](/docs/public/disaster-recovery.md#google-kubernetes-engine-features) section in the *Cloud Platform Disaster Recovery Guide*.

## AWS Examples

### HA Scheme

Refer to the [Integration With Amazon OpenSearch](/docs/public/managed/amazon.md) section.

### DR Scheme

Not applicable

## Azure Examples

### HA Scheme

The same as [On-Prem Examples HA Scheme](#on-prem-examples).

### DR Scheme

The same as [On-Prem Examples DR Scheme](#on-prem-examples).

# Upgrade

## Common

In the common way, the upgrade procedure is the same as the initial deployment. You need to follow `Release Notes` and `Breaking Changes` in the version you install to find details.
If you upgrade to a version which has several major diff changes from the installed version (e.g. `0.2.8` over `0.0.3`),
you need to check `Release Notes` and `Breaking Changes` sections for `0.1.0` and `0.2.0` versions.

## Scale-In Cluster

OpenSearch does not support reducing the number of nodes without additional manipulations to move data replicas from nodes being removed,
or understanding that there are enough data replicas on the remaining nodes, or data replicas can be moved to other nodes automatically without data loss.

## Rolling Upgrade

OpenSearch supports rolling upgrade feature with near-zero downtime.

### Operator rolling upgrade feature

According to [Rolling Upgrade](https://docs.opensearch.org/latest/migrate-or-upgrade/rolling-upgrade) article in the OpenSearch documentation
the cluster should be prepared before performing the rolling upgrade procedure.
The operator can perform the rolling upgrade on its own following the recommendations.

In order to enable that functionality set `opensearch.rollingUpdate` parameter to `true` and use default update strategies in master and data stateful sets.

If operator crashes or restarts while performing rolling upgrade procedure, upgrade will be continued after the operator is restored.

#### Algorithm description

##### Preparation

1. Operator checks that OpenSearch stateful set has `OnDelete` update strategy. Which OpenSearch stateful set will be used depends on installation mode.
2. Operator checks for at least one non-updated replica.
3. Operator checks that OpenSearch is healthy.

If all criteria are accepted then operator starts rolling upgrade procedure. Otherwise, the rolling upgrade procedure is skipped.

##### Rolling Upgrade procedure

1. Operator disables OpenSearch shard replication.
2. Operator sends request to OpenSearch to perform flush procedure.
3. Operator deletes non-updated OpenSearch pods one by one waiting for OpenSearch to become ready.
4. Operator enables OpenSearch shard replication.

## CRD Upgrade

Custom resource definition `OpenSearchService` should be upgraded before the installation if the new version has major changes.
<!-- #GFCFilterMarkerStart# -->
The CRD for this version is stored in [crd.yaml](/operator/charts/helm/opensearch-service/crds/crd.yaml) and can be applied with the following command:

```sh
kubectl replace -f crd.yaml
```
<!-- #GFCFilterMarkerEnd# -->
It can be done automatically during the upgrade with [Automatic CRD Upgrade](#automatic-crd-upgrade) feature.

### Automatic CRD Upgrade

It is possible to upgrade CRD automatically on the environment to the latest one which is presented with the installing version.
This feature is enabled by default if the `DISABLE_CRD` parameter is not `true`.

Automatic CRD upgrade requires the following cluster rights for the deployment user:

```yaml
  - apiGroups: [ "apiextensions.k8s.io" ]
    resources: [ "customresourcedefinitions" ]
    verbs: [ "get", "create", "patch" ]
```

## Migration

### Migration to OpenSearch 3.x (OpenSearch Service 2.x.x)

**Important**: The Opensearch recommends upgrading from version 2.19 for more stable operation.

If your cluster has indices **created on OpenSearch 1.x**, they must be migrated (reindexed) before or during the
upgrade to 3.x; otherwise they can cause compatibility issues. A pre-upgrade/pre-install Helm hook can run the
migration automatically when `migration.enabled: true`. For details, prerequisites, and troubleshooting, see
[Indices migration (1.x to 2.x for 3.x upgrade)](/docs/public/indices-migration.md).

There are the following breaking changes:

| Change                                                     | Description                                                                                                                                                                                                   |
|------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Removal of deprecated non-inclusive terminology**        | Terms like `whitelist` / `blacklist`, `master`, etc., were fully removed. They are now replaced with `allow_list` / `deny_list`, `cluster_manager`, and other modern terminology.                             |
| **Strict document `_id` length limit — 512 bytes**         | All REST API operations (including Bulk API) now reject documents whose `_id` exceeds **512 bytes**. Previously, some bulk operations allowed longer IDs.                                                     |
| **JSON processing limits — depth and field name length**   | OpenSearch 3.x introduces new default limits on JSON **nesting depth** and **maximum field name length**. This affects any REST API request containing JSON (indexing, update, bulk, search body, templates). |
| **Nested query/mapping depth limit**                       | New setting: `index.query.max_nested_depth` (default: **20**). Deeply nested queries or object mappings may now fail with a validation error.                                                                 |
| **Changes in output format of some `/_nodes` API metrics** | Example: `total_indexing_buffer_in_bytes` now returns raw bytes, while `total_indexing_buffer` returns a human-readable value. Scripts or monitoring tools relying on old formats may break.                  |
| **Removal of deprecated index/cluster settings**           | Many old settings (e.g., `index.store.hybrid.mmap.extensions`) were fully removed. REST API will return an error if they are used.                                                                            |

### OpenSearch Dashboards

There are the following breaking changes:

| Change                               | Description                                                                            |
|--------------------------------------|----------------------------------------------------------------------------------------|
| `discover:newExperience`             | This configuration setting has been **removed** in OpenSearch 3.x.                     |
| **DataGrid table**                   | The DataGrid-based table view has been **removed** from Discover.                      |
| **Dashboards Visualizations plugin** | The entire plugin, including **Gantt chart visualization**, has been **removed**.      |
| **Legacy Notebooks**                 | Notebooks stored in the `.opensearch-observability` index are **no longer supported**. |

**Important**: A minio version from 2025-01-20 is required. [Support AWS S3 new checksums](https://github.com/minio/minio/issues/20845#issuecomment-2604259537)

### Migration to OpenSearch 2.x (OpenSearch Service 1.x.x)

There are the following breaking changes:

1. The `type` parameter has been removed from all OpenSearch API endpoints. Instead, indices can be categorized by document type.
   For more details, see [Remove mapping types](https://github.com/opensearch-project/opensearch/issues/1940) issue.
2. The OpenSearch recommends TLS for REST layer if security is enabled. So, by default all layers (`transport`, `admin`, `rest`) are encrypted since 2.x version of OpenSearch.
   For more details, see [Security Admin](https://opensearch.org/docs/2.4/security/configuration/security-admin/#basic-usage) article in OpenSearch documentation and
   [Disabled TLS for REST is an unsupported configuration](https://github.com/opensearch-project/documentation-website/issues/913) issue.

**Important**: By default, TLS certificates for all layers (`transport`, `admin`, `rest`) are self-signed,
so you will not be able to communicate with the OpenSearch without specifying corresponding certificate. For more details, refer to the [TLS Encryption](/docs/public/tls.md) section.

If you need migrate to OpenSearch Service `1.x.x` (with OpenSearch 2.x) from previous version there are the following rules:

**If TLS enabled:**

* No additional steps required, upgrade as is from any OpenSearch Service version.

**If TLS disabled:**

* Disable OpenSearch TLS on REST layer with property (`opensearch.tls.enabled: false`).
* Depending on the installed OpenSearch Service version:
  * if `0.2.4` (or newest) version installed just proceed with upgrade.
  * if version before `0.2.4` installed, you need previously upgrade to version `0.2.4` to migrate security configuration to new format and then install required `1.x.x` version.

**ArgoCD upgrades:**

When upgrading from OpenSearch 1.x to 2.x via ArgoCD, the StatefulSet spec changes significantly (for example,
the `node.master` environment variable is replaced by `node.roles`). ArgoCD's merge strategy cannot remove
these extra environment variables from existing StatefulSets, which causes the upgrade to fail.

To handle this automatically, the chart includes a **resource migration** pre-upgrade hook
(`resourceMigration.enabled: true` by default). This hook inspects each OpenSearch StatefulSet for the
`node.master` environment variable (a marker of the 1.x spec). If found, it deletes the StatefulSet with
`--cascade=orphan`, preserving the running pods while allowing the new StatefulSet to be created with the
correct 2.x spec.

No manual intervention is required as long as `resourceMigration.enabled` is `true`. The same job also removes the
`pvc-changed-by-job-from` annotation set by an external PVC resizer job, see
[Persistent Volume Extension and Reduction](#persistent-volume-extension-and-reduction). If you prefer to handle
the StatefulSet cleanup manually, set `resourceMigration.enabled: false` and delete the affected StatefulSets
yourself before upgrading:

```bash
kubectl -n <namespace> delete statefulset <statefulset-name> --cascade=orphan
```

For the full list of resource migration parameters, refer to the [Resource Migration](#resource-migration) section.

### Resource Migration

The resource migration job is a `pre-install`/`pre-upgrade` Helm hook that automatically detects and removes
OpenSearch 1.x StatefulSets that are incompatible with OpenSearch 2.x. This is required when upgrading via
ArgoCD, because ArgoCD's merge strategy cannot remove extra environment variables (such as `node.master`)
from existing StatefulSets. The job deletes affected StatefulSets with `--cascade=orphan`, which preserves
running pods while allowing Helm to recreate the StatefulSet with the correct 2.x spec.

The job iterates over all configured OpenSearch StatefulSets (master, data, arbiter depending on deployment
topology). If a StatefulSet does not exist or does not contain the `node.master` environment variable, it is
skipped.

The job also removes the `pvc-changed-by-job-from` annotation from the PVCs in the release namespace, even when no
StatefulSet exists. The PVC sizes are already checked when the chart is rendered, see
[Persistent Volume Extension and Reduction](#persistent-volume-extension-and-reduction). If the job cannot list or
patch the PVCs, the deployment fails.

### Migration From OpenDistro Elasticsearch

OpenSearch Service allows migration from OpenDistro Elasticsearch deployments.

**Note**: If you need to migrate from Elasticsearch 6.8 cluster to OpenSearch, refer to [Migrate From Elasticsearch Service](#migrate-from-elasticsearch-68-service).

OpenSearch also can be deployed with the same name as OpenDistro Elasticsearch installation:

```yaml
nameOverride: "elasticsearch"
fullnameOverride: "elasticsearch"
```

In this case no necessary to perform steps for the persistent volume migration because names of entities are the same. But this is not recommended way, because OpenSearch is the different solution.

**Note**: Refer to the general [Prerequisites](#prerequisites) and perform the necessary steps before the deployment.

#### Manual Migration Steps

The following steps should be performed from the host with installed `kubectl`, `helm` and `cluster-wide` rights to the cluster.

1. Uninstall existing OpenDistro Elasticsearch Helm release:

   For Deployer installations:

    ```sh
    helm uninstall elasticsearch-service
    ```

   Or all resources if previous installation was not Helm-based:

    ```sh
    kubectl delete all --all -n {NAMESPACE}
    kubectl delete secret --all -n {NAMESPACE}
    kubectl delete configmap --all -n {NAMESPACE}
    ```

2. Patch existing persistent volumes of Elasticsearch data (not snapshot) to `Retain` policy:

   ```sh
   kubectl patch pv <your-pv-name> -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
   ```

   You can get the persistent volume names from the persistent volume claims via ```kubectl get pvc```.
3. Delete existing persistent volume claims of Elasticsearch data (not snapshot):

   ```sh
   kubectl delete pvc <your-pvc-name>
   ```

4. Patch existing persistent volumes of Elasticsearch data (not snapshot) to available status:

   ```sh
   kubectl patch pv <your-pv-name> -p '{"spec":{"claimRef": null}}'
   ```

5. Deploy OpenSearch service specifying the previous persistent volumes and storage class for OpenSearch persistent parameters and previous persistent volume claim for snapshot:

    ```yaml
    opensearch:
      master:
        replicas: 3
        persistence:
          enabled: true
          storageClass: local-storage
          persistentVolumes:
            - pv-elasticsearch-1
            - pv-elasticsearch-2
            - pv-elasticsearch-3
      snapshots:
        enabled: true
        persistentVolumeClaim: pvc-elasticsearch-snapshots
    ```

   Any deployment mode can be used.

#### Backup and Restore

With this approach snapshots collected on Elasticsearch side and restored on OpenSearch side. This migration also requires manual steps.

**Prerequisites**: Elasticsearch and OpenSearch clusters should be installed with enabled independent snapshots storages (Separate snapshot PVC with access from all Elasticsearch/OpenSearch pods)

1. Perform manual backup on Elasticsearch side:
   * From any Elasticsearch pod, run the backup procedure (all pods have access to snapshots, so it doesn't matter, what pod to choose here and below):

     ```bash
     curl -XPUT -u username:password "http://localhost:9200/_snapshot/${SNAPSHOTS_REPOSITORY_NAME:-snapshots}/${SNAPSHOT_NAME:-elasticsearch_snapshot}?wait_for_completion=true"
     ```

     With Elasticsearch `username:password` specified.

   * Check the snapshot status and indices from response.

2. Copy `snapshots` directory from Elasticsearch side:

   * Use `kubectl` with config on Elasticsearch cluster:

     ```bash
     kubectl cp elasticsearch-pod-name:/usr/share/elasticsearch/snapshots ./snapshots/ -n elasticsearch-namespace
     ```

     With `elasticsearch-pod-name` and `elasticsearch-namespace`. Snapshots will be copied to local path `./snapshots`.

3. Copy `snapshots` directory from local environment to OpenSearch cluster:

   * Use `kubectl` with config on OpenSearch cluster

     ```sh
     kubectl cp ./snapshots/ opensearch-pod-name:/usr/share/opensearch -n opensearch-namespace
     ```

     With `opensearch-pod-name` and `opensearch-namespace`. Snapshots will be copied from local path `./snapshots`.

4. Perform manual restore on OpenSearch side:

   * From any OpenSearch pod run restore procedure

     ```bash
     curl -XPOST -u username:password "http://localhost:9200/_snapshot/${SNAPSHOTS_REPOSITORY_NAME:-snapshots}/${SNAPSHOT_NAME:-elasticsearch_snapshot}/_restore"
     ```

     With OpenSearch `username:password` specified and `SNAPSHOT_NAME` the same, that was defined for backup on Elasticsearch side.

   * Check that response is `"accepted":true`. Otherwise, some problem occurred and described in response, such as already existing open index in new cluster,
     but if OpenSearch cluster has clean installation, no conflicts expected. If such problem reproduced, close or delete indices that already exists or use renaming pattern.
   
#### Migrate From Elasticsearch 6.8 Service

It is also possible to migrate from Elasticsearch 6.8 installations, but only with manual steps.

##### Migrate Elasticsearch 6.8 Persistent Volumes

1. Folder rights

   If previously Persistent Volumes `hostPath` folders were created with rights `100:101` it is necessary to change folders owner to `1000:1000`.

   If running as `root` user is allowed, you need to add the following deploy parameters:

    ```yaml
    opensearch:
      securityContextCustom:
        runAsUser: 1000
        fsGroup: 1000
      fixMount:
        enabled: true
        securityContext:
          runAsUser: 0
    ```

   If running as `root` user is not allowed, you need to change folders owner manually:

    ```yaml
    chown 1000:1000 -R /data/pv1
    ```

   The same for the snapshot persistent volume.

2. Naming and Persistent Volume Claims

   If persistent volume claims exist and have naming `pvc-opensearch-0(1,2)` then you can use them without specifying storage class or persistent volume names.

   If you use `hostPath` predefined persistent volumes, you need to specify `nodes` to assign pods:

    ```yaml
    opensearch:
      master:
        persistence:
          nodes:
            - node-1
            - node-2
            - node-3
    ```

   If persistent volume claims have another naming you have to specify both `persistentVolumes` and `nodes` during deployment.

   If persistent volumes were created with `storageClass` you need to specify it without specifying `nodes`.

   Creating new persistent volume claims for existing utilized persistent volumes requires you to unbind persistent volumes from previous claims. You can do it with the following command:

    ```sh
    kubectl patch pv pv1 -p '{"spec":{"claimRef": null}}'
    ```

   Old persistent volume claims should be removed with removing deployments of previous installation.

##### Manual Migration From Elasticsearch 6.8

1. Perform steps from [Migrate Elasticsearch 6.8 Persistent Volumes](#migrate-elasticsearch-68-persistent-volumes).
2. Delete previous deployments

   Delete previous Helm release. For example:

    ```sh
    helm uninstall elasticsearch-service -n elasticsearch-cluster
    ```

   Delete previous non-Helm resources. For example:

    ```sh
    kubectl delete secret --all -n elasticsearch-cluster
   
    kubectl delete configmap --all -n elasticsearch-cluster
    ```

3. Install OpenSearch release.

### Declarative Physical Database Registration

If the `PhysicalDatabase` CRD (`dbaas.netcracker.com/v1`) is available in the cluster during Helm rendering and
`dbaasAdapter.enabled` is `true`, the physical database is registered declaratively:

* Helm creates the `<release>-physical-db` `PhysicalDatabase` custom resource and the `dbaas-operator-credentials-reader` `Role`/`RoleBinding` that allow
  the DBaaS Operator `dbaas-operator` service account to `get` the DBaaS adapter secret.
* The OpenSearch DBaaS adapter does not register itself in DBaaS aggregator (`registrationEnabled` is ignored) and
  exposes the authenticated `GET /api/v2/adapter/physical_database` endpoint, which DBaaS Operator uses to register
  the physical database.

If the CRD is not available, the adapter registers itself as before. The CRD availability is checked only during
Helm rendering, so rerun Helm upgrade after the CRD is installed. By default, the DBaaS Operator namespace is derived
from `API_DBAAS_ADDRESS` (`<protocol>://<aggregator>.<namespace>:<port>`). Set
`dbaasAdapter.declarativeRegistration.operatorNamespace` explicitly only to override the derived value.

For troubleshooting, see [Declarative DBaaS Registration Issues](/docs/public/troubleshooting.md#declarative-dbaas-registration-issues).

### DBaaS Adapter Migration

There is no migration between the Elasticsearch DBaaS adapter and the OpenSearch DBaaS adapter, because they use different approaches for managing resources and different microservice clients.

If you want to upgrade OpenSearch service from `0.0.2` or lower version to `0.0.3` or higher version, you need to decide which DBaaS adapter you want to use.
If you want to continue using the Elasticsearch DBaaS adapter, you have to update your installation parameters and replace the following part:

```yaml
dbaasAdapter:
  enabled: true
  ...
```

with the following:

```yaml
elasticsearchDbaasAdapter:
  enabled: true
  ...
```

If you want to use the OpenSearch DBaaS adapter, you have to manually adapt service with one of the following options:

* Edit `physical_database` table in Postgres that is used by DBaaS aggregator:

  * Find the record in the `physical_database` table that matches your `physical_database_identifier` with the following command:

    ```text
    select * from physical_database where physical_database_identifier='<physical_database_identifier>';
    ```

  * Change the type of the found physical database from `elasticsearch` to `opensearch` with the following command:

    ```text
    update physical_database set type = 'opensearch' where physical_database_identifier='<physical_database_identifier>';
    ```

  * Restart DBaaS aggregator.

* Add or update `dbaasAdapter.dbaasAggregatorPhysicalDatabaseIdentifier` parameter in OpenSearch service parameters during its installation. For example,

  ```yaml
  dbaasAdapter:
    ...
    dbaasAggregatorPhysicalDatabaseIdentifier: "opensearch-dbaas-adapter"
  ```

  **Pay attention**, the value of this parameter should differ from the default value (the name of namespace where OpenSearch service is located).

## Rollback

OpenSearch does not support rollback with downgrade of a version. In this case, you need to do the following steps:

1. Deploy the previous version using the `Clean Install` mode of Deployer.
2. Restore the data from backup.

# Additional Features

## Multiple Availability Zone Deployment

When deploying to a cluster with several availability zones, it is important that OpenSearch pods start in different availability zones.

### Affinity

You can manage pods' distribution using `affinity` rules to prevent Kubernetes from running OpenSearch pods on nodes of the same availability zone.

**Note**: This section describes deployment only for `storage class` persistent volumes (PV) type because with predefined PV, the OpenSearch pods are started on the nodes
that are specified explicitly with persistent volumes. In that way, it is necessary to take care of creating PVs on nodes belonging to different availability zones in advance.

#### Replicas Fewer Than Availability Zones

For cases when the number of OpenSearch pods (value of the `opensearch.master.replicas` parameter) is equal to or less than the number of availability zones,
you need to restrict the start of pods to one pod per availability zone. You can also specify additional node affinity rule to start pods on allowed Kubernetes nodes.

For this, you can use the following affinity rules:

<details>
<summary>Click to expand YAML</summary>

```yaml
opensearch:
  master:
    affinity: {
      "podAntiAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": [
          {
            "labelSelector": {
              "matchLabels": [
                "role": "master"
              ]
            },
            "topologyKey": "topology.kubernetes.io/zone"
          }
        ]
      },
      "nodeAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": {
          "nodeSelectorTerms": [
            {
              "matchExpressions": [
                {
                  "key": "role",
                  "operator": "In",
                  "values": [
                    "compute"
                  ]
                }
              ]
            }
          ]
        }
      }
    }
```

</details>

Where:

* `topology.kubernetes.io/zone` is the name of the label that defines the availability zone. This is the default name for Kubernetes 1.17+. Earlier, `failure-domain.beta.kubernetes.io/zone` was used.
* `role` and `compute` are the sample name and value of label that defines the region to run OpenSearch pods.

#### Replicas More Than Availability Zones

For cases when the number of OpenSearch pods (value of the `opensearch.master.replicas` parameter) is greater than the number of availability zones, you need to restrict the start of pods to
one pod per node and specify the preferred rule to start on different availability zones. You can also specify an additional node affinity rule to start the pods on allowed Kubernetes nodes.

For this, you can use the following affinity rules:

<details>
<summary>Click to expand YAML</summary>

```yaml
opensearch:
  master:
    affinity: {
      "podAntiAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": [
          {
            "labelSelector": {
              "matchLabels": [
                "role": "master"
              ]
            },
            "topologyKey": "kubernetes.io/hostname"
          }
        ],
        "preferredDuringSchedulingIgnoredDuringExecution": [
          {
            "weight": 100,
            "podAffinityTerm": {
              "labelSelector": {
                "matchLabels": [
                  "role": "master"
                ]
              },
              "topologyKey": "topology.kubernetes.io/zone"
            }
          }
        ]
      },
      "nodeAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": {
          "nodeSelectorTerms": [
            {
              "matchExpressions": [
                {
                  "key": "role",
                  "operator": "In",
                  "values": [
                    "compute"
                  ]
                }
              ]
            }
          ]
        }
      }
    }
```

</details>

Where:

* `kubernetes.io/hostname` is the name of the label that defines the Kubernetes node. This is a standard name for Kubernetes.
* `topology.kubernetes.io/zone` is the name of the label that defines the availability zone. This is a standard name for Kubernetes 1.17+. Earlier, `failure-domain.beta.kubernetes.io/zone` was used.
* `role` and `compute` are the sample name and value of the label that defines the region to run OpenSearch pods.
