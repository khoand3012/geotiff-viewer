# The versions are fixed. A newer GDAL or Go is a change here, with a new run of
# "make test".
FROM golang:1.27.5 AS golang

# The Go checks, run by compose.test.yaml. Nothing of the project is copied: it
# is mounted when the checks run.
FROM ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 AS checks
COPY --from=golang /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH \
    CGO_ENABLED=0 \
    GOTOOLCHAIN=local \
    GOPATH=/go \
    GOCACHE=/cache/go-build \
    HOME=/tmp
# A new volume takes the owner of its folder here. Without this, the caches
# belong to root and the user cannot write to them.
RUN mkdir -p /go/pkg/mod /cache/go-build && chown -R 10001:10001 /go /cache
USER 10001:10001
WORKDIR /src
