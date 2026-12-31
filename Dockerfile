# check=error=true
FROM scratch AS ci
# v1.0.0-dev.51
ADD https://github.com/escarcelle/ci.git#06c27ae315732b3422b87622eaf3525c619be4de:licenses /

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
ENV GOTOOLCHAIN=auto
COPY --from=ci / /ci/
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/trial-app . \
    && sh /ci/collect-licenses.sh --name trial-app

FROM alpine:3.25 AS base
ARG PKG_REFRESH=static
RUN echo "package refresh: $PKG_REFRESH" && apk upgrade --no-cache

FROM alpine:3.25 AS licenses
RUN apk add --no-cache bzip2 curl lzip spdx-licenses-text tar xz zstd
COPY --from=ci / /ci/
COPY --from=base /lib/apk/db/installed /image/lib/apk/db/installed
COPY --from=base /etc/alpine-release /image/etc/alpine-release
COPY --from=base /etc/apk/arch /image/etc/apk/arch
RUN sh /ci/collect-licenses.sh --apk /image

FROM base
COPY --from=build /out/trial-app /usr/local/bin/trial-app
COPY --from=build /out/usr/share/licenses/ /usr/share/licenses/
COPY --from=licenses /out/usr/share/licenses/ /usr/share/licenses/
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=2s --timeout=3s --retries=3 --start-period=5s CMD ["trial-app", "health"]
ENTRYPOINT ["trial-app"]
