# The versions are fixed. A newer GDAL or Go is a change here, with a new run of
# "make test".
FROM golang:1.27.5 AS golang
FROM ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 AS gdal

# The web pages.
FROM node:26.15.1-slim AS web
WORKDIR /src/web
# The packages first, so that a change of the source does not load them again.
COPY web/package.json web/package-lock.json ./
RUN npm ci
# .dockerignore says which files these are.
COPY web/ ./
RUN npm run build

# The server.
FROM golang AS build
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN go build -trimpath -o /out/server ./cmd/server

# The Go checks, run by compose.test.yaml. Nothing of the project is copied: it
# is mounted when the checks run.
FROM gdal AS checks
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

# The app, run by compose.yaml. It is the last stage, so that a plain
# "docker build" makes it.
FROM gdal AS app
COPY --from=build /out/server /app/server
COPY --from=web /src/web/dist /app/web
# A new volume takes the owner of this folder.
RUN mkdir /data && chown 10001:10001 /data
# An environment variable wins over .env. So an older .env cannot move the data
# out of the volume.
ENV ADDR=0.0.0.0:8080 \
    DATA_DIR=/data \
    WEB_DIR=/app/web
# The server reads .env from here.
WORKDIR /app
USER 10001:10001
EXPOSE 8080
CMD ["/app/server"]
