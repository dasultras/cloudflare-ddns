FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:d34389256c71ba781b9caf896befc399bc5327885fe91de8d3edf449a6c04b2c AS build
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
