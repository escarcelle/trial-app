# check=error=true
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/trial-app . \
    && install -D -m 644 -t /out/licenses/trial-app LICENSE NOTICE \
    && install -D -m 644 "$(go env GOROOT)/LICENSE" /out/licenses/go/LICENSE

FROM alpine:3.25
ARG PKG_REFRESH=static
RUN echo "package refresh: $PKG_REFRESH" \
    && apk upgrade --no-cache \
    && install -d /usr/share/licenses \
    && apk info >/usr/share/licenses/APK-MANIFEST
COPY --from=build /out/trial-app /usr/local/bin/trial-app
COPY --from=build /out/licenses/ /usr/share/licenses/
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=2s --timeout=3s --retries=3 --start-period=5s CMD ["trial-app", "health"]
ENTRYPOINT ["trial-app"]
