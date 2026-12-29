FROM ghcr.io/super-linter/super-linter:slim-v9.0.0

# The CI job (Lint Code Base / run-lint) copies the shared linter config from
# netcracker/.github and runs `zizmor --config .github/linters/zizmor.yaml
# <changed workflow files>`. That shared configuration is not reachable from
# this pod, so the copy of it used by the failing run is supplied here, byte for
# byte as it was in the job's artifacts.
COPY zizmor.yaml /cfg/zizmor.yaml

COPY .github/workflows/clean.yml /workspace/.github/workflows/clean.yml

# zizmor's exit code is a bit flag: 14 = error-severity findings present,
# 13 = warnings only. The failing run reported an error[unpinned-uses] in
# clean.yml, so this check passes only when no error-severity finding remains.
RUN zizmor --config /cfg/zizmor.yaml /workspace/.github/workflows/clean.yml \
      && echo "unexpected exit 0" && exit 1 \
    || test $? -eq 13
