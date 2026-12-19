# Build both tools from locked source so fixes to Go and transitive
# dependencies apply even when upstream binaries have not been rebuilt.
FROM golang:1.27.5-alpine3.25 AS tools
WORKDIR /tools
COPY backup-tools/go.mod backup-tools/go.sum ./
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
RUN go mod download && go mod verify
RUN go build -mod=readonly -trimpath \
      -ldflags="-s -w -X k8s.io/component-base/version.gitVersion=$(go list -m -f '{{.Version}}' k8s.io/kubernetes)" \
      -o /out/kubectl k8s.io/kubernetes/cmd/kubectl && \
    go build -mod=readonly -trimpath \
      -ldflags="-s -w -X github.com/minio/mc/cmd.CommitID=77f82e18b5401a65958f1619df6ebb994634bd88" \
      -o /out/mc github.com/minio/mc

FROM alpine:3.25.1
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates sqlite tzdata curl
COPY --from=tools /out/ /usr/local/bin/

# Default timezone (can be overridden by TZ env var)
ENV TZ=Asia/Jakarta

# Create scripts directory
RUN mkdir -p /scripts

WORKDIR /app

# Default command (overridden by k8s command)
CMD ["/bin/sh"]
