FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod *.go ./
ARG TARGETOS TARGETARCH
RUN mkdir /health && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /ddns .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /ddns /ddns
COPY --from=build --chown=65532:65532 /health/ /tmp/
USER 65532:65532
HEALTHCHECK --interval=1m --timeout=5s CMD ["/ddns", "-health"]
ENTRYPOINT ["/ddns"]
