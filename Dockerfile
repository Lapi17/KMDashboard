FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH TARGETVARIANT
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY go.mod *.go ./
COPY web ./web
RUN go vet ./... && go test ./...
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} go build -trimpath -ldflags="-s -w" -o /out/kmdashboard . && mkdir /out/data

# nothing but the program: no shell, no package manager
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/kmdashboard /kmdashboard
COPY --from=build --chown=1000:1000 /out/data /data
USER 1000:1000
ENV GOMEMLIMIT=48MiB
EXPOSE 8080 8081
VOLUME /data
HEALTHCHECK --interval=30s --timeout=5s CMD ["/kmdashboard", "-health"]
ENTRYPOINT ["/kmdashboard"]
