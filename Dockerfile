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
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${BUILD_VERSION}" -o /knell .
COPY LICENSE NOTICE ./
# v1.0.0-dev.39
ADD https://github.com/escarcelle/ci.git#e156e7969b1d0d50e0bfedea23c918267fa4bf58:licenses /ci/
RUN --mount=type=cache,target=/go/pkg/mod \
    sh /ci/collect-licenses.sh --name trial-app .

FROM scratch

# CA bundle for the TLS connections to the services.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder --chmod=755 /knell /knell
COPY --from=builder /out/usr/share/licenses /usr/share/licenses

# Non-root numeric uid:gid (scratch has no /etc/passwd). knell binds a high
# port and writes only to /data, so it never needs root.
USER 65534:65534
EXPOSE 9190 9191
HEALTHCHECK --interval=30s --timeout=5s --retries=3 --start-period=15s \
    CMD ["/knell", "health"]
ENTRYPOINT ["/knell"]
