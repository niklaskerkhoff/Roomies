# Report 002 – Production Readiness (interim)

**Status: M1–M8 are implemented on `handover/002-production-readiness`, the end-to-end check is missing.**
The production image and `make e2e` did not run because the Docker disk is too full, see "Incident".
That is why the branch is not merged into `develop` yet.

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
| M8 | Complete manifest with shortcuts and screenshots, icons, favicons, iOS start screens, update prompt, app badge, security review, e2e tests (written, not run) |

## Checked

- `make test` (all Go packages, 112 Vitest tests), `make lint` and `make check-gen` pass on the final state.
- `make audit` (after M6): nothing found, after the update to Go 1.27.5 (1.27.0 had 16 known vulnerabilities).
- `make dev` starts the stack. Tasks and flat were viewed at 1280×800, the shop at 768×1024: not broken.
- CSP (after M6): a production binary was opened in a browser on the main screens, no violations.
- Backup and restore: dump of copied demo data, rows deleted, restored, counts identical. A dump from
  1 November was deleted by the 14-day rule, one from 5 December was kept.

## Not checked

- **Production image:** not built since the changes to `docker/Dockerfile`, `.dockerignore` and
  `compose.yaml` (`read_only`, dropped capabilities). So `make check-image` did not run either, and
  "no secrets in the image" is not confirmed.
- **`make e2e`:** neither the new tests nor the adapted old ones have ever run. They cover the account
  flow, forgotten password, reset link from the CLI, locked login, CSP on the main screens, manifest,
  service worker and Chromium's installability errors.
- **Service worker:** update prompt and badge on push were only checked by unit tests of their parts
  and the type checker.
- **Installability** was not checked by hand. Notch and home-indicator areas were only handled in CSS,
  not viewed on a device or simulator.
- The workflows in `.github/` have not run.

## Security review (ASVS level 1)

| Area | Result |
|---|---|
| Secrets in the git history | none, only passwords of tests and the demo household |
| Access control | `isolation_test.go` walks the spec: strangers get 403 on every household endpoint. New: a test that only 7 listed operations work without a session |
| Handler tests | exist for all new endpoints |
| Logging | route patterns instead of paths, so no tokens |

Fixed:

- Invites stayed valid after their admin had moved out or lost the role.
- Control characters were accepted in names and titles; a NUL byte caused a 500.
- Parallel logins could use any amount of memory (19 MiB per hash). Now limited to two per CPU.

Left open:

| Severity | Finding |
|---|---|
| medium | Somebody who knows an e-mail address can keep that account locked by entering wrong passwords |
| low | `email_taken` tells whether an address has an account (accepted in the handover) |

## Incident: Docker disk full

On 2026-12-13 at about 00:33 the image build filled the disk of the Docker VM (58 GB), which is shared with
other projects. `roomies-dev-db-1` crashed and a run of the Go tests failed. Cause: the 2.6 GB Playwright
image had been pulled for the screenshots and the build started after a look at the disk of the Mac
only, not at the one of the VM. The build was stopped; the `roomies` builder, its cache and the
Playwright image were removed. No other container stopped, and none logged a full disk. The dev
database recovered with its data.

3.0 GB are free. Building and testing need more than that. Roomies itself could free about 2 GB: the
images `roomies-dev-*` and the volumes `roomies-dev_go-build` and `roomies-dev_go-mod` of the old dev
setup are unused. The unused build cache of the default builder takes 21 GB, but belongs to other projects.

## Open

1. Free space, then build the image and run the tests. With little space do it one after the other:
   `make build check-image`, `make docker-clean`, and only then pull Playwright.
2. Start the app container of `compose.yaml` once.
3. `make docker-clean`, finish this report, merge with `--no-ff` into `develop`.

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

- The e2e tests run the admin commands with the binary copied out of the image, because the image has no shell.
- The e2e stack trusts `X-Forwarded-For` from localhost, so every test has its own address for the rate limits.
- The push message carries the number of due tasks of one household; the open app shows the same.

## Known issues

- 5 registrations per hour and address can be too few when a whole flat signs up on the same Wi-Fi.
- The volumes `roomies-dev_go-build` and `roomies-dev_go-mod` of the old dev setup are unused.

## Commands

`go` and `pnpm` must be on the `PATH` (they were not on this machine).

```bash
make dev && make seed
make test lint audit check-gen
make screenshots   # needs the dev stack, pulls the Playwright image (2.6 GB)
make e2e
```
