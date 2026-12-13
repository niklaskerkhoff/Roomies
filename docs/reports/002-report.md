# Report 002 – Production Readiness

| | |
|---|---|
| **Handover** | [002](../handovers/002-production-readiness.md) |
| **Date** | 2026-12-13 |
| **Status** | M1–M8 done and merged into `develop` |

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
| M8 | Complete manifest with shortcuts and screenshots, icons, favicons, iOS start screens, update prompt, app badge, security review, e2e tests |

## Checked

| Check | Result |
|---|---|
| `make test`, `make lint`, `make check-gen`, `make audit` | pass on the final state (114 Vitest tests, all Go packages, no known vulnerabilities) |
| Production image | builds, 17.7 MB, user 65532. Contains only the server and system files, no secrets |
| `make check-image` | passes, and fails for an image with other variables |
| App of `compose.yaml` (`read_only`, no capabilities) | starts, registration and `admin list-users` work, first backup written |
| E2E, 13 tests | pass, also 130 of 130 in ten repetitions, see the note below |
| CSP | no violation on 11 screens; the detector was checked with a forbidden script |
| Manifest | Chromium reports no installability errors apart from the incognito mode of Playwright |
| Backup and restore | counts identical after a restore, dumps older than 14 days are deleted |
| Wide windows | tasks and flat at 1280×800, shop at 768×1024: not broken |

**Note on the e2e runs:** the image was built once and passed the 12 tests that existed then. The later
fixes (update prompt, undo offer) were tested with the same image, but with a server binary built on the host
mounted into it. `roomies:latest` on this machine is therefore older than the code: run `make build`
before using it.

## Not checked

- The real install dialog (DevTools, Application panel) was not opened by hand.
- Nothing was tried on a phone or simulator: notch, home indicator, iOS start screens, app badge, real push service.
- The workflows in `.github/`, including Trivy, have not run.

## Bugs found by the e2e tests

- "Neu laden" did nothing on a page that was open since the very first visit. The library also reloaded
  other tabs without asking.
- The confirmation with "Rückgängig" was lost when the live update arrived before the answer of the
  server (since handover 001, about 1 in 12 under load).
- `make check-image` always succeeded on macOS because of a `grep` syntax error.
- The push test asked Chromium for open notifications, which it closes at once in the container. It
  now records what the service worker shows.

## Security review (ASVS level 1)

| Area | Result |
|---|---|
| Secrets | none in the git history (only passwords of tests and the demo household), none in the image |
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

Afterwards the unused images `roomies-dev-*` and the volumes `roomies-dev_go-build` and `roomies-dev_go-mod`
of the old dev setup were deleted with permission. 4.2 GB are free. `make e2e` in one go needs about
4 GB, so with little space run the steps one after the other (Docker's free space, not the Mac's, counts):

```bash
docker run --rm --entrypoint df postgres:17-alpine -h /
make check-image e2e/.bin/server
make docker-clean
docker compose -f compose.e2e.yaml up --exit-code-from e2e --abort-on-container-exit
docker compose -f compose.e2e.yaml down -v
docker image rm mcr.microsoft.com/playwright:v1.66.0-noble
```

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
- Requests that a browser cancels are logged as errors with status 500.

## Commands

`go` and `pnpm` must be on the `PATH` (they were not on this machine).

```bash
make dev && make seed
make test lint audit check-gen
make screenshots   # needs the dev stack, pulls the Playwright image (2.6 GB)
make e2e
```
