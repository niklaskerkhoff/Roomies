# Roomies

Pixel-art flat-share (WG) app: chores with fair rotation, shopping list, effort points with a reward shop, and a status board. Go backend + PostgreSQL, React PWA in a pnpm monorepo (prepared for a later React Native app).

## How we work
- Planning happens outside this repo. Work arrives as handovers in `docs/handovers/NNN-*.md`. Read the whole handover before starting; it is the spec.
- Never modify `docs/handovers/`. Put your notes and reports in `docs/reports/`.
- Work through a handover's milestones in order. A milestone is done when its tests pass and `make dev` starts the stack.
- If something is ambiguous, pick the simplest option consistent with the handover, record the decision in your report, and continue. Stop and ask only if it would contradict a decision the handover marks as fixed.
- When a handover is finished (or you have to stop early), write `docs/reports/NNN-report.md`: what was built, deviations and why, known issues, exact commands to run and test.

## Environment
- Keep the host clean: Postgres, Go, Node, code generation and tests all run in Docker, driven by `make`. Do not install toolchains or databases on the host.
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
Keep this list up to date once they exist: `make dev`, `make test`, `make lint`, `make gen`.
