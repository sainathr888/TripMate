# syntax=docker/dockerfile:1
# Review-app image: Go API, Next.js server and a Caddy basic-auth proxy in one machine.
# Build context is the repo root: fly deploy --dockerfile deploy/review/Dockerfile .

FROM golang:1.27-bookworm AS api
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api

FROM node:26-bookworm-slim AS web
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm install -g pnpm@12.26.0
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

FROM caddy:2.11.9 AS caddy

FROM node:26-bookworm-slim
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1
WORKDIR /app
COPY --from=caddy /usr/bin/caddy /usr/local/bin/caddy
COPY --from=api /out/api /app/api
COPY --from=web /src/web/.next/standalone /app/web
COPY --from=web /src/web/.next/static /app/web/.next/static
COPY deploy/review/Caddyfile deploy/review/start.sh /app/
USER node
EXPOSE 8000
CMD ["/app/start.sh"]
