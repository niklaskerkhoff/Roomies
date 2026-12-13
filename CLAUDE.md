# Roomies

Pixel-art flat-share (WG) app: chores with fair rotation, shopping list, effort points with a reward shop, and a status board. Go backend + PostgreSQL, React PWA in a pnpm monorepo (prepared for a later React Native app).

## How we work
- Planning happens outside this repo. Work arrives as handovers in `docs/handovers/NNN-*.md`. Read the whole handover before starting; it is the spec.
- Never modify `docs/handovers/`. Put your notes and reports in `docs/reports/`.
- Work through a handover's milestones in order. A milestone is done when its tests pass and `make dev` starts the stack.
- If something is ambiguous, pick the simplest option consistent with the handover, record the decision in your report, and continue. Stop and ask only if it would contradict a decision the handover marks as fixed.
- When a handover is finished (or you have to stop early), write `docs/reports/NNN-report.md`: what was built, deviations and why, known issues, exact commands to run and test.

## Environment
- Build, test and lint with the host's Go and Node (pnpm), driven by `make`. Databases (Postgres) always run in Docker; do not install databases or other toolchains on the host.
- Docker disk space is limited and shared with other projects. Build the production image and run `make e2e` (Playwright stays in Docker) only once, at the end of a handover. Build images only for the host architecture; multi-arch builds happen only in GitHub Actions.
- Check `docker system df` before large builds. Use a dedicated buildx builder for this project so its cache can be removed on its own. Afterwards remove this project's dangling images and build cache; never touch other projects' containers, images, volumes or cache.
- Code, tests, comments and docs in English. UI text in German via i18n keys.

## Git
- Integration branch is `develop` (create it from `main` if missing; initialize the repo with `main` if it doesn't exist yet).
- One branch per handover: `handover/NNN-short-name`, created from `develop`.
- Commit small, logical steps using Conventional Commits (`feat(backend): …`, `fix(web): …`, `test: …`, `chore: …`, `docs: …`), at least one per milestone. Tests must pass before each commit.
- Never commit secrets or `.env` files; keep `.gitignore` up to date.
- Never push, never force anything, never rewrite history.
- When a handover is done, merge its branch into `develop` (`--no-ff`) and delete the handover branch.
- Never commit to or merge into `main`.

## Commands
Keep this list up to date (`make help` prints all targets). They need Go, Node with pnpm (`corepack enable`) and Docker:
- `make dev`: dev stack with hot reload on http://localhost:5173, Ctrl+C stops it; `make down` stops the database
- `make seed`: demo household in the dev database
- `make test`: Go and Vitest tests (`make test-go`, `make test-web`)
- `make lint` / `make fmt`: go vet, golangci-lint, ESLint, tsc / gofmt
- `make audit`: govulncheck and pnpm audit
- `make gen`: regenerate code after editing `api/openapi.yaml`, `backend/queries/` or migrations (`make check-gen` verifies)
- `make migrate-new name=…`: new goose migration
- `make sprites`: regenerate placeholder sprites and icons
- `make screenshots`: regenerate the screenshots of the web manifest (needs `make dev` and `make seed`)
- `make vapid`: new Web Push keys
- `make build`: production image for this machine, built with the `roomies` buildx builder
- `make e2e`: builds the image and runs the Playwright smoke tests against it
- `make docker-clean`: removes the build cache and dangling images of this project
