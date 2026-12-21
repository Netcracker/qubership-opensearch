# Developer Guide

## Dev-Kit

### Operator Framework Terminal

The common developer case is changing CRD structure. After the changes, the all related Golang files should be
re-generated. To simplify work with Golang Operator Framework, the dev-kit has specific terminal.

To run it, need to go to `dev-kit/` directory and run `terminal.sh` file.

The `terminal.sh` file runs docker-compose with operator-framework image and mount to the project.

In the running terminal the developer can go to `opensearch-service-operator` directory and work with it.

Use it when `operator-sdk` is not installed locally: it runs `operator-sdk:v1.42` in Docker with `operator/`
mounted at `/opensearch-service-operator` (uses `winpty` on Windows).

```sh
cd operator/dev-kit
./terminal.sh        # Builds and enters the operator-sdk container
make generate        # Regenerate DeepCopy code from operator/api/
make manifests       # Regenerate CRDs in config/crd/bases
make unit-test       # Run operator unit tests (go test -tags unit)
```

More information can be found in [Operator guide](/docs/internal/operator-guide.md).
