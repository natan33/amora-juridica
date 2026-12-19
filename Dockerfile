# Imagem única: o Go serve a API e o build do React.
# Multi-arch: docker buildx build --platform linux/amd64,linux/arm64 .
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.23-alpine AS backend
WORKDIR /src
COPY backend/go.mod ./
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /portal ./cmd/portal

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget \
 && adduser -D -u 10001 portal
WORKDIR /app
COPY --from=backend /portal /app/portal
COPY --from=web /web/dist /app/web/dist
USER portal
ENV PORT=8080 STATIC_DIR=/app/web/dist
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/saude || exit 1
ENTRYPOINT ["/app/portal"]
