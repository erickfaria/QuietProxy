FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/quietproxy/ ./cmd/quietproxy/
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -o /quietproxy ./cmd/quietproxy

RUN mkdir -m 700 /data && chown 65532:65532 /data
FROM scratch
COPY --from=build --chown=65532:65532 /data /data
COPY --from=build /quietproxy /quietproxy
COPY --from=build /usr/local/go/LICENSE /licenses/Go
COPY LICENSE /licenses/QuietProxy
USER 65532:65532
ENTRYPOINT ["/quietproxy"]
