# syntax=docker/dockerfile:1
ARG GO_VERSION=1.26
ARG DOCKER_CLI_TAG=29-cli

# ---- build: DHI Go dev image (has a shell and the toolchain) ----
FROM dhi.io/golang:${GO_VERSION}-alpine3.23-dev AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/docker-ai ./cmd/docker-ai

# ---- runtime: DHI Docker CLI image (no shell, no package manager, non-root) ----
# docker-ai runs the docker CLI, so the runtime needs it; dhi.io/static has none.
# The base runs as root by default; we drop to its built-in nonroot user.
# To reach the host socket, run with --group-add <socket gid> (see docs).
FROM dhi.io/docker:${DOCKER_CLI_TAG}
COPY --from=build /out/docker-ai /usr/local/bin/docker-ai
USER 65532:65532
ENV HOME=/home/nonroot
ENTRYPOINT ["/usr/local/bin/docker-ai"]
