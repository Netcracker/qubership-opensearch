# Note: this uses host platform for the build, and we ask go build to target the needed platform, so we do not spend time on qemu emulation when running "go build"
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 as builder
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH

ENV GOSUMDB=off \
    CGO_ENABLED=0 \
    GO111MODULE=on

WORKDIR /workspace

# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum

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
