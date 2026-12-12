# Report 002 – Production Readiness (interim)

**Status: stopped early after M7.** M1–M7 are committed on `handover/002-production-readiness`. M8, the
production image, `make e2e` and the merge into `develop` are still open.

## Done

| # | Content |
|---|---|
| M1 | Go and Node on the host, only Postgres in Docker |
| M2 | Task settings with an effective date (`task_settings`), engine uses the values valid on each day |
| M3 | Password policy, devices, password/e-mail change, reset links, account deletion, export, invite mode, page "Konto" |
| M4 | `audit_log`, `server admin reset-link / revoke-sessions / list-users` |
| M5 | `TRUSTED_PROXIES`, rate limits in Postgres, account lock with backoff, waiting time in the UI |
| M6 | CSP and other headers, server timeouts, `<NAME>_FILE`, minimum secret length, demo data behind the tag `dev`, govulncheck, `pnpm audit`, Dependabot, Trivy, check of the image environment |
| M7 | `compose.yaml` with backup service and log rotation, `.env.example`, deployment runbook |

## Checked

- `make test` and `make lint` passed after M6 (M7 changed no code). `make check-gen` passed after M4.
- `make audit`: nothing found, after the update to Go 1.27.5 (1.27.0 had 16 known vulnerabilities).
- CSP: a production binary was opened in a browser on the main screens, no violations.
- Backup and restore: dump of copied demo data, rows deleted, restored, counts identical. A dump from
  1 November was deleted by the 14-day rule, one from 5 December was kept.

## Not checked

- The production image was not built since the changes to `docker/Dockerfile`, `.dockerignore` and
  `compose.yaml` (`read_only`, dropped capabilities). `make check-image` has not run yet.
- `make e2e` did not run. The existing tests have not been adapted: all of them share one address,
  so the limit of 5 registrations per hour will probably break them. Idea: set `TRUSTED_PROXIES` in
  `compose.e2e.yaml` and send a different `X-Forwarded-For` per test.
- The service worker could not be checked, the browser used for the checks does not support any.
- The workflows in `.github/` have not run.

## Open

- **M8 PWA:** manifest fields, shortcuts, screenshots; icons, favicon, splash screens; content type of
  `manifest.webmanifest` (currently `text/plain`); update prompt instead of the automatic reload;
  layout on wide screens; app badge; Playwright test for manifest and service worker; installability.
- **M8 security review** against ASVS level 1, including the git history, and that the isolation test
  covers all new endpoints. Finding so far: invites of an admin who has moved out stay valid.
- **E2E tests** from §10: account flow, forgotten password, reset link from the CLI, locked login, CSP.
- One `make e2e`, then `make docker-clean`; complete this report; merge with `--no-ff` into `develop`.

## Decisions and deviations

- Changes to task settings have the granularity of a day: a change today replaces another one of today.
- `PASSWORD_RESET_DELIVERY=email` is refused at startup until it is implemented.
- In invite mode `/config` reports `open` while the instance has no users.
- Push subscriptions belong to a session: a device that is signed out gets no more notifications.
- The common passwords are the 10,000 most common ones with at least 10 characters (SecLists, MIT).
- Deleting an account also clears absence notes and forfeits the points of former memberships.
- Wrong current passwords on the page "Konto" count towards the account lock.
- Invite lookup, invite accept, reset request and reset page have separate counters of 10 per 15 minutes.
- IPv6 clients are limited per /64 network.
- CSP: stricter than required (no `unsafe-inline`). Only addition: the WebSocket URL in `connect-src`,
  because older Safari versions do not count it as `'self'`.
- `make dev ARGS=-d` no longer exists. Go tests use the dev Postgres, `TEST_DATABASE_URL=` selects testcontainers.
- Third-party GitHub actions are pinned to commits.

## Known issues

- Somebody who knows an e-mail address can keep that account locked by entering wrong passwords.
- 5 registrations per hour and address can be too few when a whole flat signs up on the same Wi-Fi.
- The volumes `roomies-dev_go-build` and `roomies-dev_go-mod` of the old dev setup are unused.

## Commands

`go` and `pnpm` must be on the `PATH` (they were not on this machine).

```bash
make dev && make seed
make test lint audit check-gen
make e2e
```
