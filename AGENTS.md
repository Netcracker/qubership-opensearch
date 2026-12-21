# AGENTS.md

Qubership OpenSearch is an enterprise OpenSearch distribution for
Kubernetes/OpenShift. It bundles a Kubebuilder-based operator, a Helm chart,
OpenSearch and OpenSearch Dashboards container images, several auxiliary
services (Go and Python), monitoring assets, and a Robot Framework
integration test suite.

## Repository Layout

Monorepo. `go.mod` files live under `operator/`, `dbaas-adapter/` and
`curator/docker/backup-docker/indices_migration_tool/`. The `curator`
(backup daemon, indices cleaner) and `monitoring` exec scripts are Python.

- `/operator` — Kubebuilder v3 operator (`projectName: opensearch-service`,
  domain `netcracker.com`). Single binary that reconciles one
  `OpenSearchService` CR (`netcracker.com/v1`) per namespace
  (`WATCH_NAMESPACE`). OpenSearch workloads (StatefulSets, Deployments) are
  rendered by the Helm chart; the operator manages configuration,
  credentials, DR and replication on top of them.
- `/operator/charts/helm/opensearch-service` — The only Helm chart. Installs
  the operator, an `OpenSearchService` CR, the OpenSearch cluster
  (master/data/arbiter/client roles), and optional components (dashboards,
  curator, DBaaS adapter, monitoring, disaster recovery, TLS init,
  integration tests, status provisioner). CRD lives in `crds/crd.yaml`.
- `/dbaas-adapter` — Go REST service implementing the DBaaS aggregator
  contract (databases/indices, users, roles, role mappings, backups, users
  recovery).
- `/curator` — Python backup daemon (`docker/backup-docker`, built on
  `qubership-backup-daemon-go`) for full and granular snapshot
  backup/restore (PV or S3), plus the Go `indices_migration_tool` and the
  `opensearch_indices_cleaner` job. Unit tests: `curator_tests.py` and
  `indices_cleaner_tests.py` next to the scripts.
- `/monitoring` — Telegraf-based image with Python exec scripts
  (`exec-scripts/*_metric.py`, unit tests alongside as `test_*.py`); Grafana
  dashboards and Prometheus alert rules are shipped in the chart under
  `operator/charts/helm/opensearch-service/monitoring`.
- `/docker-opensearch` — Custom OpenSearch images on top of
  `opensearchproject/opensearch`: extra plugins (repository-s3/gcs,
  analysis-icu/kuromoji) and helper scripts (health checks,
  reconfiguration, shard relocation). Subdirs `2x/` and `3x/` build
  OpenSearch 2.x and 3.x.
- `/docker-opensearch-dashboard` — OpenSearch Dashboards images (`2x/`,
  `3x/`). In both image folders a change usually has to be applied to
  `2x/` and `3x/`.
- `/tls-init` — Job image that generates TLS certificates.
- `/docker-transfer` — `FROM scratch` image used to ship charts and docs.
- `/integration-tests` — Robot Framework suites at `robot/tests/opensearch/`.
- `/demo` — Legacy Docker Compose demos; not usable for integration tests.
- `/openspec` — OpenSpec change proposals (`changes/`).
- `/agent-packages`, `apm.yml` — APM packages for AI agents (the
  `troubleshoot-opensearch` skill).
- `/docs/public` — User documentation; `/docs/internal` — developer docs.
  Operator code layout (controllers, reconcilers, watchers, util) is in
  [docs/internal/operator-guide.md](docs/internal/operator-guide.md#operator-code-organization).
- `/operator/Makefile` — Drives operator codegen and tests (`make generate`,
  `make manifests`, `make unit-test`).

## Prohibited Actions

Do not run the following unless the user explicitly asks for it:

- `git commit`, `git push`, `git rebase`, `git reset --hard`, force pushes, or
  any command that rewrites history or changes remote branches and PRs.
- `kubectl`, `oc` or `helm install|upgrade|uninstall|rollback` against a
  cluster, or any command that reads or uses a kubeconfig (`--kubeconfig`,
  `KUBECONFIG`, `~/.kube/config`).
- `make install`, `make uninstall`, `make deploy`, `make undeploy` and
  `make run` in `operator/` — they act on the cluster from `~/.kube/config`.
- `make docker-push`, `make bundle-push`, `make catalog-push`, `docker push`
  or any other push to a container registry.
- `robot` suites or any `curl`/client calls against a deployed OpenSearch,
  Consul, S3 or other real environment.
- Commands that print or export secrets and credentials (e.g. `kubectl get
  secret -o yaml`, decoding secret values), or that write them into files
  that may be committed.

Use only local checks that need no environment (`go test`, `make unit-test`,
Python `unittest`, `docker build`, `helm template`). If a check needs a
cluster, say so and leave it to the user or CI.

## Compatibility Rules

All changes MUST be backward compatible.

### CRDs

- Add new functionality through new optional fields. Do not remove, rename
  or change the semantics or shape of existing fields.
- If a breaking change is unavoidable, stop and ask the user for explicit
  approval before adding a new API version.
- Do not edit generated files by hand (`operator/api/v1/zz_generated.deepcopy.go`,
  CRDs in `operator/config/crd/bases` and `config/crd/old`). After editing
  anything under `operator/api/`, run `make generate` and `make manifests`,
  and sync the chart CRD in
  `operator/charts/helm/opensearch-service/crds/crd.yaml` from that output
  (never edit it otherwise). Use the dev-kit if `operator-sdk` is not
  installed locally (see below).

### Helm Charts

- Every new parameter MUST have a sensible default; never break existing
  values files. Do not remove, rename or change the shape of existing
  values, and do not change their defaults in a breaking way.
- Document every new parameter in `docs/public/installation.md` and keep
  `values.schema.json` in sync (`operator/dev-kit/make_json_schema.sh`).
- Reuse shared templates in `templates/_helpers.tpl` for labels,
  annotations, images and security contexts.
- Every change must be tested with `helm template` (e.g. with the chart's
  `example.yaml` or `external.yaml` values files).

## Dev-Kit (Operator Code Generation)

Use when `operator-sdk` is not installed: runs `operator-sdk:v1.42` in Docker
with `operator/` mounted at `/opensearch-service-operator` (uses `winpty`).

```sh
cd operator/dev-kit
./terminal.sh        # Builds and enters the operator-sdk container
make generate        # Regenerate DeepCopy code from operator/api/
make manifests       # Regenerate CRDs in config/crd/bases
make unit-test       # Run operator unit tests (go test -tags unit)
```

## Integration Tests

Suites at `integration-tests/robot/tests/opensearch/` (`smoke`,
`authentication`, `backup`, `dbaas`, `ha`, `prometheus`, `image_tests` tagged
`opensearch_images`) run against a deployed OpenSearch: the chart runs them
as a pod with tags from `integrationTests.tags` (default `smoke`); CI uses
`.github/workflows/run_tests.yaml`.

### Mandatory – every change must be tested

- Any change in docker folders where Dockerfiles are placed must be tested
  with Docker build. Use the build context from
  `.qubership/docker-build-config.cfg`: the curator image is built from the
  repository root (`indices_migration_tool` references `dbaas-adapter`
  via a `replace` directive), the other images from their own top-level
  folder.
- Any code change must be covered with unit tests (`go test` for
  `operator` and `dbaas-adapter`, Python `unittest` for `curator` and
  `monitoring/exec-scripts`).
- Any functional feature of components that can be tested without redeploy
  must be covered with Robot Framework tests.
- Before submitting any change to `curator`, `dbaas-adapter` or
  `integration-tests` folders, run **at minimum** the `smoke`, `backup` and
  `dbaas` tagged suites.

```sh
cd operator && make unit-test          # tests need -tags unit; plain go test ./... runs none
cd dbaas-adapter && go test ./...
cd monitoring/exec-scripts && python -m unittest discover -p "test_*.py"
cd curator/docker/backup-docker/scripts && python -m unittest curator_tests
cd curator/opensearch_indices_cleaner/scripts && python -m unittest indices_cleaner_tests
robot -i smokeORbackupORdbaas ./tests   # inside the integration-tests pod, from ${ROBOT_HOME}
```

Go unit tests also run during `docker build` of the operator and
dbaas-adapter images, so they are checked in CI. Python unit tests are not
run in CI — run them locally (dependencies: `monitoring/docker/config/requirements.txt`,
`curator/opensearch_indices_cleaner/docker/requirements.txt`, and the pip
packages pinned in `curator/docker/backup-docker/Dockerfile`).

See the "Integration Tests" section of
[docs/public/installation.md](docs/public/installation.md#integration-tests)
for parameters, tags and deployment.

Parameters, tags and deployment: [docs/public/installation.md](docs/public/installation.md#integration-tests).

## Helm chart checks

After changing a Helm chart or its values profiles, run these from the
repository root:

```bash
helm lint operator/charts/helm/opensearch-service

for chart in operator/charts/helm/opensearch-service; do
  for profile in "$chart"/value-profiles/*.yaml; do
    helm template test "$chart" -f "$profile" \
      --api-versions gateway.networking.k8s.io/v1 \
      --api-versions networking.k8s.io/v1/Ingress > /dev/null &&
      echo "PASS $profile" || echo "FAIL $profile"
  done
done
```

The lint command must succeed and every profile must print `PASS`.
