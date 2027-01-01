# check=error=true
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY *.go ./
COPY internal/ internal/
COPY docs/openapi.go docs/openapi.json docs/api-reference.html docs/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tocsin .
COPY LICENSE NOTICE ./
# v1.0.0-dev.61
ADD https://github.com/escarcelle/ci.git#8e029bc03ff207ddf30dbe245699d96e550502df:licenses /ci/
RUN --mount=type=cache,target=/go/pkg/mod \
    sh /ci/collect-licenses.sh --name trial-app .

FROM scratch

# CA bundle for the TLS connections to the services.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder --chmod=755 /tocsin /tocsin
COPY --from=builder /out/usr/share/licenses /usr/share/licenses

# Non-root numeric uid:gid (scratch has no /etc/passwd). tocsin binds a high
# port and writes only to /data, so it never needs root.
USER 65534:65534
EXPOSE 9190 9191
HEALTHCHECK --interval=30s --timeout=6s --retries=3 --start-period=15s \
    CMD ["/tocsin", "health"]
ENTRYPOINT ["/tocsin"]
