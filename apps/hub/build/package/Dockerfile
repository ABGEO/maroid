# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

ARG GO_VERSION=1.27.5
ARG DEBIAN_RELEASE=trixie
ARG DISTROLESS_DEBIAN=debian13
ARG DISTROLESS_VERSION=nonroot@sha256:90ec1ffea069bc956aefca8e868eaf22db7126950e25fc63913c07a5c518ec75

FROM golang:${GO_VERSION}-${DEBIAN_RELEASE} AS builder

WORKDIR /src

RUN --mount=type=cache,target=/go/pkg/mod \
  --mount=type=bind,source=go.mod,target=go.mod \
  --mount=type=bind,source=go.sum,target=go.sum \
  go mod download && go mod verify

ARG VERSION=dev
ARG REVISION=unknown

RUN --mount=type=bind,target=. \
  --mount=type=cache,target=/go/pkg/mod \
  --mount=type=cache,target=/root/.cache \
  CGO_ENABLED=1 go build \
    -ldflags="-s -w -X github.com/abgeo/maroid/apps/hub/internal/buildinfo.Version=${VERSION} -X github.com/abgeo/maroid/apps/hub/internal/buildinfo.Revision=${REVISION}" \
    -trimpath \
    -o /usr/bin/hub \
    ./cmd

FROM gcr.io/distroless/base-${DISTROLESS_DEBIAN}:${DISTROLESS_VERSION} AS runtime

ARG VERSION=dev
ARG REVISION=unknown

LABEL org.opencontainers.image.title="maroid-hub" \
  org.opencontainers.image.description="The host process of Maroid. It loads the plugins." \
  org.opencontainers.image.source="https://github.com/abgeo/maroid" \
  org.opencontainers.image.version="${VERSION}" \
  org.opencontainers.image.revision="${REVISION}"

COPY --from=builder /usr/bin/hub /usr/bin/hub

ENTRYPOINT ["/usr/bin/hub"]
