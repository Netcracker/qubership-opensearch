# Registry and mirror overrides for internal builds. The defaults are the public
# upstreams, so `docker build .` without arguments is unchanged. The base images
# resolve through the Docker daemon registry mirror and stay literal here.
#
# Internal build example:
#   docker build \
#     --build-arg APK_REPO=<mirror>/alpine \
#     --build-arg PIP_INDEX_URL=<mirror>/api/pypi/simple \
#     --build-arg GOPROXY=<mirror>/api/go \
#     -t qubership-opensearch-curator .
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa as builder
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://proxy.golang.org,direct

ENV GOSUMDB=off

# Build context must be repo root (see .qubership/docker-build-config.cfg: context ".").
# Layout matches go.mod replace ../../../../dbaas-adapter => /workspace/dbaas-adapter
WORKDIR /workspace
COPY dbaas-adapter /workspace/dbaas-adapter
COPY curator/docker/backup-docker/indices_migration_tool/go.mod curator/docker/backup-docker/indices_migration_tool/go.sum /workspace/curator/docker/backup-docker/indices_migration_tool/
WORKDIR /workspace/curator/docker/backup-docker/indices_migration_tool
RUN go mod download

COPY curator/docker/backup-docker/indices_migration_tool/main.go main.go
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} GO111MODULE=on go build -a -o migration_tool main.go

FROM ghcr.io/netcracker/qubership-backup-daemon-go:0.1.31
ARG TARGETOS
ARG TARGETARCH
ARG APK_REPO=""
ARG PIP_INDEX_URL=https://pypi.org/simple

WORKDIR /
ENV ELASTICSEARCH_CURATOR_HOME=/opt/elasticsearch-curator

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

COPY curator/backup-daemon.conf /etc/backup-daemon.conf
COPY curator/docker/backup-docker/scripts ${ELASTICSEARCH_CURATOR_HOME}
COPY curator/docker/backup-docker/config/curator.yml ${ELASTICSEARCH_CURATOR_HOME}/config/curator.yml
COPY curator/docker/backup-docker/actions ${ELASTICSEARCH_CURATOR_HOME}/actions
COPY curator/docker/backup-docker/docker-entrypoint.sh /docker-entrypoint.sh
COPY --from=builder --chown=${USER_UID} /workspace/curator/docker/backup-docker/indices_migration_tool/migration_tool ${ELASTICSEARCH_CURATOR_HOME}

RUN apk add --no-cache wget python3 python3-dev py3-pip \
    && apk update \
    && apk upgrade

#https://peps.python.org/pep-0668/
RUN apk add --no-cache wget python3 py3-pip \
    && pip install --break-system-packages --upgrade pip setuptools wheel \
    && pip install --break-system-packages \
        opensearch-py==2.5.0 \
        elasticsearch==7.17.12 \
        curator-opensearch==0.0.13 \
        "Flask<2.1" \
        "Werkzeug==2.3.8" \
        urllib3 \
        "click<8"

#Download necessary tools
RUN set -x \
    && wget \
        --no-check-certificate \
        -nv \
        -O /usr/bin/kubectl \
        "https://dl.k8s.io/v1.35.12/bin/linux/${TARGETARCH}/kubectl" \
    && chmod +x /usr/bin/kubectl

#Download jq
RUN apk add --update --no-cache curl apk-tools \
    && apk add --update --no-cache wget \
    && wget -O "jq-linux32" \
    "https://github.com/stedolan/jq/releases/download/jq-1.5/jq-linux32" \
    && mv "jq-linux32" "/usr/local/bin/jq" \
    && chmod +x /docker-entrypoint.sh \
    && chmod -R 777 ${ELASTICSEARCH_CURATOR_HOME} \
    && chmod +x "/usr/local/bin/jq"


RUN set -x \
    && python3 -m unittest discover -s ${ELASTICSEARCH_CURATOR_HOME} -p "*_tests.py"

RUN chmod +x ${ELASTICSEARCH_CURATOR_HOME}/*

# Upgrade tools to avoid vulnerabilities
RUN apk add --update --upgrade --no-cache \
    pcre2 libcurl curl

USER 1000:0

WORKDIR ${ELASTICSEARCH_CURATOR_HOME}

ENTRYPOINT ["/docker-entrypoint.sh"]
