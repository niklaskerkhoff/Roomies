# Roomies

Pixel-art flat-share (WG) app: chores with fair rotation, shopping list, effort points with a
reward shop, and a status board. Go + PostgreSQL backend, React PWA in a pnpm monorepo.

## Development

Only Docker and `make` are needed on the host.

```bash
make dev     # http://localhost:5173, hot reload for backend and web app
make test    # Go unit + integration tests (testcontainers) and Vitest
make lint    # go vet, golangci-lint, ESLint, tsc
make gen     # regenerate code after editing api/openapi.yaml, SQL queries or migrations
```

Run `make help` for all targets. Ports can be changed with `WEB_PORT` and `DB_PORT`.

### Layout

| Path | Content |
|---|---|
| `api/openapi.yaml` | Single source of truth for the HTTP API |
| `backend/` | Go server; `internal/fairness` is the pure rotation engine |
| `packages/{api,core,scene,i18n}` | Shared TypeScript without DOM access (reusable in React Native) |
| `apps/web` | React PWA and PixiJS renderer |
| `assets/` | Sprite manifest and generated placeholder sprites |
| `docs/` | Handovers (specs) and reports |

## Production

```bash
cp .env.example .env   # set SESSION_SECRET and APP_BASE_URL
docker compose up -d --build
```

The app listens on `127.0.0.1:${APP_PORT}` (default 8080) and runs its migrations on start.
TLS and the reverse proxy live outside of this project.
