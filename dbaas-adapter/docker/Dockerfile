# Registry and mirror overrides for internal builds. The defaults are the public
# upstreams, so `docker build .` without arguments is unchanged. The base images
# resolve through the Docker daemon registry mirror and stay literal here.
#
# Internal build example:
#   docker build \
#     --build-arg APK_REPO=<mirror>/alpine \
#     --build-arg GOPROXY=<mirror>/api/go \
#     -t qubership-opensearch-dbaas-adapter .

# Note: this uses host platform for the build, and we ask go build to target the needed platform, so we do not spend time on qemu emulation when running "go build"
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa as builder
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH
ARG APK_REPO=""
ARG GOPROXY=https://proxy.golang.org,direct

ENV GOSUMDB=off \
    CGO_ENABLED=0 \
    GO111MODULE=on

WORKDIR /workspace

# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

RUN apk add --no-cache git

# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the go source
COPY api api
COPY backup backup
COPY basic basic
COPY client client
COPY cluster cluster
COPY cmd cmd
COPY common common
COPY health health
COPY physical physical
COPY server server


RUN go mod tidy

RUN go test -v ./...

#RUN go test -v ./adapter...
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -a -o main cmd/main.go

FROM scratch
COPY --from=builder /workspace/main /bin/sh

USER 1000:0

CMD ["/bin/sh", "-mode", "service"]
