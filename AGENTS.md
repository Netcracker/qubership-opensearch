# AGENTS.md

## Helm chart checks

After changing a Helm chart or its values profiles, run these from the
repository root. They need Helm 3 or later and a Bash shell, but no cluster.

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
