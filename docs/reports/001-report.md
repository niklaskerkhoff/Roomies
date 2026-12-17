# Report 001 – Initial implementation

| | |
|---|---|
| **Handover** | [001](../handovers/001-initial-implementation.md) |
| **Date** | 2026-12-12 |
| **Status** | M0–M7 done, M8 done except for a real run on GitHub and a server |

## What was built

| Milestone | Result |
|---|---|
| M0 | pnpm monorepo, Go module, OpenAPI → Go/TypeScript generation, sqlc, goose, dev and production compose files, Makefile, CI |
| M1 | Registration, login (cookie and bearer), households, invite links, roles, moving out, character editor |
| M2 | `internal/fairness`: pure engine with all 14 cases from §6.9 including the property test |
| M3 | Rooms, tasks, completions, undo, absences, home, room detail, task editor, statistics |
| M4 | WebSocket hub, cache invalidation in `core`, shopping list with quantities and suggestions |
| M5 | `SceneModel`, PixiJS renderer, 7 room templates, dirt stages, particles, bus stop for absent members |
| M6 | Points with deadline, ledger, shop, vouchers (buy, redeem, fulfill, cancel) |
| M7 | Web Push with VAPID, scheduler, per-type switches, install hint, offline start, crash screen |
| M8 | Image workflow for GHCR (amd64 and arm64), deployment docs in the README |

## Run and test

Only Docker and `make` are needed.

```bash
make dev    # http://localhost:5173
make seed   # demo household, in a second terminal; logins: backend/internal/seed/seed.go
make test   # Go (race detector, real Postgres) and Vitest
make lint
make check-gen
make e2e    # 7 Playwright tests against the production image
```

Production: `cp .env.example .env`, set `SESSION_SECRET`, then `docker compose up -d --build`.

## Verification

| Check | Result |
|---|---|
| Go tests with `-race`, golangci-lint | pass |
| Vitest | 98 tests pass |
| ESLint (including the DOM ban for `core` and `scene`), tsc, `make check-gen` | pass |
| `make e2e` | 7 of 7 pass; also 70 of 70 in ten repetitions |
| All 51 API handlers | covered by handler tests; `isolation_test.go` walks the spec and checks that strangers get 403 |
| Image build for amd64 and arm64 | both build, 17–18 MB |
| GitHub workflows | pass `actionlint`, never ran on GitHub |

**Not verified**

- `make e2e` was not repeated after the last backend commit (configurable WebSocket ping interval plus
  tests), because the Docker disk was nearly full, see "Incident". Go tests and lint did run on it.
- No notification went through a real push service. Encryption, VAPID header and expired subscriptions
  are tested against a local server, and display is tested with a simulated message in Chromium.
- Nothing was tried on a physical phone or in Safari or Firefox. The arm64/amd64 images were only
  built, except for the one matching this machine.

## Incident: Docker disk full

The image builds and the Playwright image filled the disk of the Docker VM (58 GB). Between about 12:36
and 12:44 UTC, writes failed for other containers on this machine: `mueller-supplier-portal-1`
(SQLite "disk I/O error"), and from 12:40 `mueller-cloud-db-1` (Postgres restarted repeatedly with "No
space left on device"), which made `mueller-nextcloud-1` answer with status 500.

Removing images, a volume and build cache of this project solved it. All three recovered on their own
and report healthy; Postgres finished its crash recovery. Nothing in them was changed or restarted.
Requests during these minutes failed, so it is worth checking whether anything was lost, for example
uploads or orders.

About 3 GB were free afterwards. `make e2e` and `make gen` need to fetch about 4 GB again, so make
room first. Most of the space is build cache of other projects, which was left alone.

## Deviations from the handover

- **Vouchers copy title, cost and `pay_fulfiller`** when bought. Otherwise editing an offer would change
  refunds and payouts of vouchers that were already sold.
- **`push_subscriptions` has an extra `endpoint` column** (unique), so that a device belongs to the person
  who signed in last. Switched-off notification types are in `disabled_notifications`.
- **Additional endpoints:** `PATCH /me`, `PATCH /households/{hid}`, `GET /invites/{token}`,
  `GET /households/{hid}/vouchers`, `GET /push/config`, `GET/PUT /push/preferences`.
- **Additional events:** `household.changed`, `shop.changed`.
- **The body font is Jersey 10** (OFL), because digits are hard to read in Pixelify Sans, which is used for
  headings.

## Decisions where the handover was open

Fairness and tasks
- Debt that a former member receives later, from a completion whose window reaches back before they left,
  is shared at once among those eligible on that day. It stays if nobody is eligible.
- Changing the participants of a task applies to its whole history.
- Moving back in creates a new membership with balance 0.
- "Share" in the statistics counts completions, not effort.
- The end of an absence is the day of return. If absences overlap, the latest end is shown.
- Deleting a task hides it; its history stays. Deleting a room keeps its tasks without a room.
- Everybody may mark a task as done for somebody else. Admins may enter absences for others.
- The overall score of the flat is `100 · (1 − dirt / 2)` percent.

Points and shop
- The deadline of recurring tasks starts at 0:00 of the due day. Doing a task early also earns points.
- Undoing a completion can make a balance negative if the points are already spent.
- All members may create offers; only admins may change or delete them.

Accounts and security
- The last admin can neither leave nor be demoted.
- Passwords need 10 characters. Sessions last 90 days and are not extended.
- Cookies are `Secure` only if `APP_BASE_URL` is https, so that the app works on localhost.
- Unknown households answer 403 like foreign ones, so that IDs cannot be probed.
- The server only contacts public addresses for push and follows no redirects, because the endpoints come
  from users.

Notifications
- Due and overdue tasks are reported from 8:00 in the time zone of the household on.
- Messages contain a type and parameters; the service worker translates them.
- Nobody is notified about a takeover they entered themselves.
- A failed delivery is not repeated.

## Known issues

- **Login attempts are not limited.** Add a rate limit for `/api/v1/auth/` to the reverse proxy before
  opening the app to the internet.
- There is no way to reset a forgotten password (needs SMTP) or to change one in the app.
- Points can be farmed by completing a recurring task several times in a row.
- Offline, the app starts and says so, but shows no stored data. Changes made after losing the connection
  are sent when it returns, unless the app is closed before.
- Notifications and offline mode do not work with `make dev`, because it has no service worker.
- The scheduler and the WebSocket hub expect exactly one app container.

## Open questions (§17)

The defaults were kept: fulfilled favors pay the person who does them, there is no weekly summary, and
completions need no confirmation.
