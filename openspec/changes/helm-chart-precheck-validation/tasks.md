## 1. Helm chart validation

- [x] 1.1 Add `value-profiles/values-minimal.yaml`, `values-max.yaml` and `values-saas.yaml` for
      `opensearch-service`
- [x] 1.2 Add the Helm lint and per-profile render commands to `AGENTS.md`
- [x] 1.3 Run the Helm pre-check (lint, per-profile render, `kubeconform`) as part of the build

> Covers: Values Profiles, Pre-check on Build, Local Chart Checks

---

## 2. Image build workflow

- [x] 2.1 Add `build.yml` calling the pinned `docker-buildx.yml` with `config-path` and dispatch inputs
- [x] 2.2 Add `.qubership/docker-build-config.cfg` with the existing components
- [x] 2.3 Remove `dev_build.yml`, `push.yml` and `.github/scripts/matrix.sh`
- [x] 2.4 Point `run_tests.yaml` at `build.yml`
- [x] 2.5 Add the root `.actrc`
- [x] 2.6 Run `act --list` and one local image build, and check the image with `docker image inspect`
- [x] 2.7 Add a `prechecks` job calling the pinned `prechecks.yml` with `skill-paths: agent-packages/troubleshoot-opensearch/.apm/skills` and `helm-template-extra-args`, and make `multiplatform_build` depend on it via `needs`
- [x] 2.8 Bump the `docker-buildx.yml` pin to the same commit as `prechecks.yml`
- [x] 2.9 Extend the `concurrency` group and `cancel-in-progress` so a repeated push to the same non-main branch cancels its own previous build

> Covers: Shared Build Workflow, Component Configuration, Manual Dispatch Inputs, Dependent Workflows, Local
> Build with act

---

## 3. Verification

- [x] 3.1 `helm lint` and `helm template` succeed for every profile
- [x] 3.2 The pre-check passes in CI for the pull request
- [ ] 3.3 The `prechecks` job and the image build pass in CI with the new pin
