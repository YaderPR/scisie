# syntax=docker/dockerfile:1

# MinIO dejó de publicar imágenes de la edición comunitaria: se compila
# desde el código fuente oficial con una versión fijada.
ARG MINIO_RELEASE=RELEASE.2025-10-15T17-29-55Z
ARG MC_RELEASE=RELEASE.2025-08-13T08-35-41Z

FROM golang:1.24.8-alpine AS minio-builder
ARG MINIO_RELEASE
RUN apk add --no-cache ca-certificates
RUN --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOBIN=/out go install -ldflags="-s -w" \
    github.com/minio/minio@${MINIO_RELEASE}

FROM golang:1.24.8-alpine AS mc-builder
ARG MC_RELEASE
RUN apk add --no-cache ca-certificates
RUN --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOBIN=/out go install -ldflags="-s -w" \
    github.com/minio/mc@${MC_RELEASE}

FROM alpine:3.22
RUN apk add --no-cache ca-certificates curl

COPY --from=minio-builder /out/minio /usr/bin/minio
COPY --from=mc-builder /out/mc /usr/bin/mc
COPY init-buckets.sh /usr/local/bin/init-buckets.sh
COPY policies /etc/minio/policies

RUN chmod +x /usr/local/bin/init-buckets.sh

VOLUME /data
EXPOSE 9000 9001

ENTRYPOINT ["minio"]
CMD ["server", "/data", "--console-address", ":9001"]
