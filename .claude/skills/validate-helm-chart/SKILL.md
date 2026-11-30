---
name: validate-helm-chart
description: >
  Runbook that reproduces the Helm lint and Helm template checks of the OpenSearch chart locally. Load when changing anything under `operator/charts/`, adding or editing a values profile, or reproducing a failed `Pre-check: Helm Lint` or `Pre-check: Helm Template` check.
---

# Validate the Helm chart

Use this skill after changing anything under `operator/charts/`. It reproduces
the `Pre-check: Helm Lint` and `Pre-check: Helm Template` checks. It needs
Helm 3 and a Bash shell (Git Bash on Windows), but no Kubernetes cluster. Run
both steps from the repository root.

## Runbook

1. Lint the chart with its default values:

   ```bash
   helm lint operator/charts/helm/opensearch-service
   ```

2. Render the chart with each values profile:

   ```bash
   chart=operator/charts/helm/opensearch-service
   (
     status=0
     profiles=$(find "$chart/values-profiles" -maxdepth 1 -type f \
       \( -name '*.yaml' -o -name '*.yml' \) | sort)
     for profile in $profiles; do
       if helm template opensearch "$chart" -f "$profile" \
         --api-versions gateway.networking.k8s.io/v1 > /dev/null; then
         echo "PASS $profile"
       else
         echo "FAIL $profile"
         status=1
       fi
     done
     exit "$status"
   )
   ```

Both steps must exit with code 0. The second step renders every profile, even
after one fails. Warnings and `[INFO]` messages do not fail either step.
