- [Introduction](#introduction)
- [Operator Code Organization](#operator-code-organization)
- [Custom Resource Definition Versioning](#custom-resource-definition-versioning)
- [Build Custom Docker Image for Operator SDK](#build-custom-docker-image-for-operator-sdk)
- [PVC Resizer Job Annotation](#pvc-resizer-job-annotation)
- [Useful Operator Commands](#useful-operator-commands)
- [Useful Helm commands](#useful-helm-commands)
- [Manual Linter Run](#manual-linter-run)

# Introduction

This guide provides the necessary information for the OpenSearch service development.

# Operator Code Organization

- `operator/api/v1` — `OpenSearchService` type. Spec sections:
  `opensearch`, `externalOpenSearch`, `dashboards`, `monitoring`,
  `dbaasAdapter`, `elasticsearchDbaasAdapter`, `curator`,
  `disasterRecovery`.
- `operator/controllers/opensearchservice_controller.go` — Main controller;
  dispatches to one reconciler per component.
- `operator/controllers/<component>_reconciler.go` — Per-component
  reconciliation logic (`opensearch`, `external_opensearch`, `dashboards`,
  `monitoring`, `dbaas_adapter`, `elasticsearch_dbaas_adapter`, `curator`,
  `disaster_recovery`). Shared helpers in `opensearchservice_reconciler.go`
  and `condition.go`.
- `operator/controllers/*_watcher.go`, `replication_manager.go` — Background
  watchers (index settings, slowlog indices, cross-cluster replication).
- `operator/disasterrecovery/` — DR HTTP server and replication checker.
- `operator/util/` — REST client, status updater, hashing, env/secret
  helpers. Operator configuration comes from env vars (`OPENSEARCH_NAME`,
  `OPENSEARCH_PROTOCOL`, `WATCH_NAMESPACE`, `LOG_LEVEL`, …) read in
  `main.go` and `util/util.go`.

# Custom Resource Definition Versioning

Custom resource definition versioning allows to have different incompatible CRD versions of the OpenSearch
service in several namespaces of OpenShift/Kubernetes. Each OpenSearch service is placed in separate
namespace and controlled by corresponding operator. Each operator reconciles the only version of the application which
it is compatible with.

## Build Custom Docker Image for Operator SDK

To make it easier to prepare Operator SDK environment, you can create `docker` image that extends
`quay.io/operator-framework/operator-sdk:v1.16` image by installing `gcc` and `git` utilities:

```dockerfile
FROM quay.io/operator-framework/operator-sdk:v1.16

RUN microdnf install --nodocs \
    gcc \
    git \
    && microdnf clean all

ENTRYPOINT ["/bin/bash"]
```

You can use this script to build the extended image:

```sh
#!/usr/bin/env bash

set -e

DOCKER_FILE=Dockerfile
IMAGE_NAME=operator-sdk-ext:v1.16

docker build \
  --pull \
  --file=${DOCKER_FILE} \
  -t ${IMAGE_NAME} \
  --no-cache \
  .

docker inspect ${IMAGE_NAME}
```

To run the environment you can use the following command:

```sh
docker run -it -v <path_to_operator>:/opensearch-service-operator operator-sdk-ext:v1.16
```

where `<path_to_operator>` is the full path to your `opensearch-service` directory.

## Create New Operator Version with API Changes

There are times when incompatible changes do not affect deployment, but most often such changes cause problems. The changes
which can be incompatible and should be monitored are described in [Backward compatibility gotchas](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api_changes.md#backward-compatibility-gotchas).
The most important of these are as following:

* Adding a new representation, since clients that only understood the old representation would not be aware of the new
  representation nor its semantics.
* Adding a new option to the set of fields, since it may not follow the appropriate conventions of the original object.
* Changing any validation rules, since it changes the assumptions about part of the API.

If API model has incompatible changes, new application version should be released. There are several steps to make it:

1. Add a new API by running the following command in the `root` directory:

    ```sh
    operator-sdk create api --version <new_version> --kind OpenSearchService --resource
    ```

   where `<new_version>` is the name of version that should appear. For example, `v2`.

   After the operation is completed, the package `api/<new_version>` has to be created.

2. Copy types structure from last active API version to
   `api/<new_version>/opensearchservice_types.go` file.

3. Add the marker `//+kubebuilder:storageversion` to the `opensearchservice_types.go` of new version and remove it for previous.

4. Change dependencies from the previous version to the new one in code of operator: `controllers` folder.
   So, in the new version reconciliation of old model is not supported.

5. Make necessary changes in API.

6. Update generated code using the following commands:

    ```sh
    make generate
    make manifests
    ```

   Make sure generated CRD `operator/config/crd/bases/netcracker.com_opensearchservices.yaml` contains new version.

7. Copy new generated CRD to `operator/charts/helm/opensearch-service/crds/crd.yaml` file.

8. Change `apiVersion` from old to new one in `operator/charts/helm/opensearch-service/templates/operator/cr.yaml` file.

# PVC Resizer Job Annotation

An external PVC resizer job can replace OpenSearch PVCs with a new size and record the previous size in the
`pvc-changed-by-job-from` annotation. The job leaves the StatefulSets scaled to 0.

* The Helm chart is responsible for validation: it fails the render when an annotated PVC requests a size that differs
  from the chart value (see `opensearch.pvcResizerGuard` in `templates/_helpers.tpl`). The operator therefore performs
  no size check.
* On every reconcile, before anything else, the operator removes the `pvc-changed-by-job-from` annotation from the
  OpenSearch PVCs (`removePVCResizerAnnotation` in `operator/controllers/opensearch_reconciler.go`). Other annotations
  are kept. PVCs are found by name, not by StatefulSet replicas, so the cleanup also works while the StatefulSets are
  scaled to 0:
  * `pvc-<statefulset>-<ordinal>` for every StatefulSet from `spec.opensearch.statefulSetNames`;
  * `pvc-<custom resource name>-snapshots`;
  * `pvc-<spec.curator.name>`, when `spec.curator` is specified.

# Useful Operator Commands

_operator-sdk_:

* `operator-sdk create api --group netcracker.com --version <new_version> --kind=OpenSearchService --resource` is
  the command to add a new custom resource definition API called OpenSearchService, with APIVersion
  `netcracker.com/<new_version>` and Kind `OpenSearchService`.
* `operator-sdk create api --group netcracker.com --version <new_version> --kind=OpenSearchService --controller`
  is the command to add a new controller to the project that will watch and reconcile the OpenSearchService resource.
* `make generate` is the command to update the generated code for the OpenSearchService resource.
  You should run this command every time when you change `opensearchservice_types.go`.
* `make manifests` is the command to update the OpenAPI validation section in the custom resource definition.
  You should run this command every time when you change `opensearchservice_types.go`.

_minikube_:

* `minikube start --kubernetes-version=v1.11.10` is the command to start minikube with specific Kubernetes version.
* `minikube dashboard` is the command to run Kubernetes dashboard.

_kubectl_:

* `kubectl config set-context $(kubectl config current-context) --namespace=${NAMESPACE}` is the command to permanently save
  the namespace for all subsequent kubectl commands in that context.
* `kubectl get crd` is the command to get custom resource definitions.

# Useful Helm Commands

* `helm template operator/charts/helm/opensearch-service/` is the command that renders templates.
* `helm install --dry-run <your-release-name> operator/charts/helm/opensearch-service/` is the command that runs template rendering with connecting
  to Kubernetes/OpenShift, but does not deploy anything.
* `helm install --debug <your-release-name> operator/charts/helm/opensearch-service/` is the command that prints additional logs which can help
  investigate issues with charts.
* `helm test charts/helm/opensearch-service/` is the command to run test suite which is stored in directory `operator/charts/helm/opensearch-service/tests`.

# Manual Linter Run

To run `golangci-lint` linter locally, you need to install it on your computer with the following command:

```sh
go install github.com/golangci/golangci-lint/cmd/golangci-lint@<version>
```

where `<version>` is `golangci-lint` version. For example, `v1.50.1`.

Make changes to the file with `golangci-lint` configuration (`.golangci.yml`) if it is necessary. Then run linter:

```sh
golangci-lint run ./... -v
```

More information about `golangci-lint` linter you can find in [official documentation](https://golangci-lint.run/).
