# syntax=docker/dockerfile:1
# check=skip=SecretsUsedInArgOrEnv

FROM node:22-alpine AS web
ENV PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1
RUN corepack enable && corepack prepare pnpm@10.28.0 --activate
WORKDIR /app/web
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.27-alpine AS server
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/webdavao-site .

FROM alpine:3
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
WORKDIR /app
COPY --from=server /out/webdavao-site ./webdavao-site
COPY --from=web /app/web/dist ./pb_public
COPY docker-entrypoint.sh ./
RUN chmod +x /app/docker-entrypoint.sh
ENV PB_DATA_DIR=/pb_data
EXPOSE 8090
ENTRYPOINT ["/app/docker-entrypoint.sh"]
