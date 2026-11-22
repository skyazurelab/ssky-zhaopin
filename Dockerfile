# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./hack/migrate

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app \
 && adduser -S -G app -u 10001 app \
 && mkdir -p /app/data/uploads /app/logs /app/manifest/config \
 && chown -R app:app /app
WORKDIR /app
COPY --from=build /out/server /usr/local/bin/server
COPY --from=build /out/migrate /usr/local/bin/migrate
COPY server/manifest/config/ /app/manifest/config/
COPY docs/db/ /app/docs/db/
ENV GF_GCFG_FILE=/app/manifest/config/config.yaml
USER app
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --retries=12 CMD wget -qO- http://127.0.0.1:8000/healthz >/dev/null || exit 1
CMD ["/usr/local/bin/server"]