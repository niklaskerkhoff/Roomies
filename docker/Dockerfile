# syntax=docker/dockerfile:1

# 1. PWA
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
RUN npm install -g pnpm@12.29.0
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/
COPY packages/api/package.json packages/api/
COPY packages/core/package.json packages/core/
COPY packages/i18n/package.json packages/i18n/
COPY packages/scene/package.json packages/scene/
RUN CI=true pnpm install --frozen-lockfile
COPY . .
RUN pnpm --filter @roomies/web build

# 2. Server with the embedded PWA
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS server
WORKDIR /src
COPY backend/ ./
COPY --from=web /app/apps/web/dist ./internal/web/dist
ARG TARGETOS TARGETARCH
# No `go mod download`: go.mod also lists the development tools.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# 3. Runtime
FROM gcr.io/distroless/static:nonroot
LABEL org.opencontainers.image.title=roomies
COPY --from=server /out/server /server
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s CMD ["/server", "healthcheck"]
ENTRYPOINT ["/server"]
