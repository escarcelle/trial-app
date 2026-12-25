FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /trial-app .

FROM scratch
COPY --from=build /trial-app /trial-app
ENTRYPOINT ["/trial-app"]
