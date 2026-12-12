# Handover 001 – Roomies: Initial Implementation

| | |
|---|---|
| **Handover** | 001 |
| **Date** | 2026-12-12 |
| **Scope** | Complete initial implementation, milestones M0–M7 (M8 deployment is optional, see §14) |
| **Repo root** | the `Roomies` folder (contains only `CLAUDE.md` and `docs/handovers/` so far) |

Roomies is a pixel-art flat-share (WG) app for chores, fair task rotation, a shared shopping list, effort points with a reward shop, and a presence/status board.

This document is the hand-off spec for a coding agent. Code, tests, comments and docs are written in **English**. The **UI language is German** (via i18n keys, so other languages can be added later).

## 0. Notes for this handover

General working rules (workflow, Docker-only, git, reports) are in `CLAUDE.md`. Specific to this handover:

- The repo is empty: start at M0, branch `handover/001-initial-implementation`.
- Scope: milestones M0–M7 from §14. M8 (image build and deployment) only if everything else is done.
- M2: implement and test the fairness engine with **every** test case from §6.9 before wiring it into the API.
- Fixed decisions are listed in §16.
- Final report: `docs/reports/001-report.md`.

---

## 1. Goals and non-goals

### Goals
- Replace Flatastic for a 4-person WG, but work for **any household size** (1–n members).
- **Fair, configuration-free task rotation** based on a balance ("debt") model that correctly handles:
  - someone taking over a task for someone else,
  - absences/vacations (with an interval-dependent grace period),
  - members moving in and out at any time.
- **Pixel-art presentation**: rooms visibly get dirtier when tasks are overdue; characters are shown in the flat or away (suitcase, bus stop).
- **Effort points** for urgent tasks, spendable in a **shop** for real-life vouchers.
- Shared **shopping list** with real-time sync.
- **PWA first**, architected so a **React Native (Expo)** app can be added later with maximal code reuse.
- Fully **dockerized**: one `docker compose up` runs everything locally; the same images run on any host.

### Non-goals (for now)
- Native apps (only prepare for them).
- Payments, multi-language UI beyond German, public sign-up/marketing pages.
- Expense splitting.
- Reverse proxy / TLS (already exists on the target VPS; the app only exposes a plain HTTP port).

---

## 2. Tech stack

### Backend
| Concern | Choice |
|---|---|
| Language | **Go** (latest stable, ≥ 1.23) |
| HTTP | Standard library `net/http` (method + path pattern routing) |
| API contract | **OpenAPI 3.1 spec, spec-first** (`api/openapi.yaml`) |
| Server stubs | `oapi-codegen` (std-http server, strict mode) |
| DB | **PostgreSQL 17** |
| DB access | `pgx/v5` + **`sqlc`** (typed queries from plain SQL) |
| Migrations | `goose` (SQL migrations, embedded into the binary, run on startup) |
| Realtime | WebSockets via `github.com/coder/websocket` |
| Password hashing | `argon2id` (`golang.org/x/crypto/argon2`) |
| Web Push | `github.com/SherClockHolmes/webpush-go` (VAPID) |
| Logging | `log/slog` (JSON in prod) |
| Config | Environment variables only |
| Tests | `go test`, table-driven; integration tests against a Postgres container (`testcontainers-go`) |

### Frontend
| Concern | Choice |
|---|---|
| Monorepo | **pnpm workspaces** |
| Language | TypeScript (strict) |
| Web app | React + Vite + `vite-plugin-pwa` |
| API client | Generated from the OpenAPI spec with `openapi-typescript` + `openapi-fetch` |
| Server state | TanStack Query |
| Client state | Zustand |
| Pixel rendering | **PixiJS v8** (web); later `@shopify/react-native-skia` (mobile) |
| Routing | React Router |
| i18n | `i18next` (keys in English, German translation file) |
| Tests | Vitest (logic), Playwright (a few E2E smoke tests) |
| Lint | ESLint + `eslint-plugin-boundaries` (enforce package layering, see §4) |

**Rationale for spec-first OpenAPI:** one contract generates both Go server interfaces and the TS client. The future React Native app reuses the same client package unchanged.

---

## 3. Repository layout

```
roomies/
├── docs/
│   ├── handovers/                # planner specs (read-only for the agent)
│   └── reports/                  # agent reports
├── api/
│   └── openapi.yaml              # single source of truth for the HTTP API
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── http/                 # handlers implementing generated interfaces, middleware
│   │   ├── auth/
│   │   ├── fairness/             # PURE package: balance + assignment engine (no DB, no IO)
│   │   ├── schedule/             # due dates, recurrence
│   │   ├── points/               # points ledger, shop logic
│   │   ├── realtime/             # websocket hub, event types
│   │   ├── notify/               # Notifier interface; webpush impl (later: expo impl)
│   │   ├── store/                # sqlc generated code + repository wrappers
│   │   └── web/                  # serves the built PWA (embedded via go:embed or from /static)
│   ├── migrations/               # goose SQL files
│   ├── sqlc.yaml
│   └── go.mod
├── packages/
│   ├── api/                      # generated TS client + thin wrapper (auth header/cookie handling)
│   ├── core/                     # domain types, pure logic, hooks (no DOM!)
│   ├── scene/                    # scene description model + renderer interface (no DOM!)
│   └── i18n/                     # translation resources (de.json)
├── apps/
│   ├── web/                      # Vite React PWA: UI components + PixiJS renderer
│   └── mobile/                   # (later) Expo app
├── assets/
│   ├── manifest.json             # sprite keys -> spritesheet + frames
│   └── placeholder/              # generated placeholder sprites (committed)
├── docker/
│   ├── Dockerfile                # multi-stage: build web, build Go, minimal runtime
│   └── Dockerfile.dev            # dev images (air for Go hot reload, vite dev server)
├── compose.yaml                  # production-like: app + postgres
├── compose.dev.yaml              # dev: postgres + backend (air) + web (vite), hot reload
├── .github/workflows/
│   ├── ci.yaml                   # lint + test
│   └── image.yaml                # (later) build & push image to GHCR
├── Makefile                      # make dev / test / gen / lint
└── README.md
```

---

## 4. Frontend architecture rules (React Native readiness)

The goal: when the Expo app is created, only **UI components** and the **scene renderer** are rewritten. Everything else is imported as-is.

1. **`packages/core` and `packages/scene` must never import** `react-dom`, `window`, `document`, `localStorage`, CSS or any browser API. Enforce via ESLint (`no-restricted-imports`, `no-restricted-globals`) and `eslint-plugin-boundaries`.
2. Platform-specific capabilities are **injected through interfaces** defined in `core`:
   - `StorageAdapter` (web: `localStorage`; RN: `AsyncStorage`/`SecureStore`)
   - `PushAdapter` (web: Push API + service worker; RN: Expo notifications)
   - `ClockAdapter` (for testability)
3. **All business/derived logic lives in `core`**, exposed as plain functions plus React hooks:
   - e.g. `useMyTasks()`, `useRooms()`, `useHouseholdScene()`, `useShoppingList()`, `useCompleteTask()`
   - pure functions: `roomDirtLevel()`, `dirtStage()`, `formatDue()`, `groupTasksByUrgency()`…
   - Hooks may use React (works in RN) but not React DOM.
4. **UI components in `apps/web` are "dumb"**: they receive data/callbacks from `core` hooks and render. No fetch calls, no business rules in components.
5. **Scene rendering is split** into:
   - `packages/scene`: builds a serializable `SceneModel` (rooms, dirt stages, characters, positions, animations to play) from domain data. Also defines `interface SceneRenderer { mount(target); update(model: SceneModel); destroy(); }`.
   - `apps/web/src/scene/PixiRenderer.ts`: PixiJS implementation.
   - Later `apps/mobile/src/scene/SkiaRenderer.tsx`.
6. **Auth must work with cookies (web) and bearer tokens (RN)** – see §9.
7. The realtime client (WebSocket wrapper that invalidates TanStack Query caches) lives in `core`, using the standard `WebSocket` global (available in both browsers and RN).

---

## 5. Domain model

All IDs are UUIDv7. All timestamps are `timestamptz` (UTC). Each household has an IANA `timezone` (default `Europe/Berlin`) used for day boundaries.

### Tables (simplified; add indexes, FKs, `created_at/updated_at` where useful)

```
users                 id, email (unique), password_hash, display_name, created_at
sessions              id, user_id, token_hash, kind ('cookie'|'bearer'), expires_at, created_at
households            id, name, timezone, created_at
memberships           id, household_id, user_id, role ('admin'|'member'),
                      joined_at (date), left_at (date, nullable)
invites               id, household_id, token_hash, created_by, expires_at, max_uses, uses
characters            id, membership_id (unique), config jsonb   -- layered sprite config, see §11
absences              id, membership_id, start_date (date, inclusive),
                      end_date (date, exclusive, nullable = open-ended), note
rooms                 id, household_id, name, template ('kitchen'|'bathroom'|'living'|'hallway'|
                      'bedroom'|'balcony'|'generic'), sort_order
tasks                 id, household_id, room_id (nullable), title, description,
                      kind ('recurring'|'one_off'),
                      interval_days (int, required for recurring),
                      effort_weight (numeric, default 1)   -- for dirt calc & stats only
                      points (int, default 0),             -- effort points awarded on completion
                      points_deadline_hours (int, nullable), -- points only if done within N h of due / creation
                      active (bool), created_at
task_participants     task_id, membership_id               -- optional; empty = all members
completions           id, task_id, membership_id (doer), completed_at,
                      assignee_membership_id (who was assigned at that moment, nullable),
                      points_awarded (int), undone_at (nullable)
shopping_items        id, household_id, name, quantity (text, nullable), added_by, added_at,
                      checked_by (nullable), checked_at (nullable)
points_ledger         id, household_id, membership_id, delta (int), reason
                      ('task'|'purchase'|'voucher_fulfilled'|'adjustment'), ref_id, created_at
shop_items            id, household_id, title, description, cost (int),
                      pay_fulfiller (bool, default true), active
vouchers              id, shop_item_id, owner_membership_id, purchased_at,
                      status ('owned'|'redeemed'|'fulfilled'|'cancelled'),
                      redeemed_at, fulfilled_by, fulfilled_at
push_subscriptions    id, user_id, kind ('webpush'|'expo'), payload jsonb, created_at
```

Notes:
- **Balances are never stored.** They are recomputed from `completions`, `absences`, `memberships`, `task_participants` (see §6). This keeps them correct when absences are entered retroactively, completions are undone, etc. With household-scale data this is cheap; add an in-memory cache invalidated on writes if needed.
- Points balance = `SUM(points_ledger.delta)` per membership.
- A user can be in multiple households (data model supports it; UI can start with one).

---

## 6. Fairness engine (core algorithm)

Package: `backend/internal/fairness` – **pure, deterministic, no IO**. Input: a snapshot of the relevant history; output: balances and the next assignee per task.

### 6.1 Definitions
- Days are **calendar days in the household timezone**. A date range `[s, e)` is start-inclusive, end-exclusive.
- For task `t` with interval `I_t` days (recurring) – for one-off tasks see §6.7.
- **Eligible members** `E_t(d)`: memberships with `joined_at ≤ d < left_at` and (if `task_participants` is non-empty) listed as participants.
- **Effective absence** of member `m` for task `t`: for each absence `[a, b)` of `m`, `m` counts as absent for `t` only on days `d` with
  `a + I_t ≤ d < b`.
  The first `I_t` days of an absence still count as present, because the member could (and should) have done the task before leaving and still contributed to the mess during that period.
- **Present** `present_t(m, d) = 1` if `m ∈ E_t(d)` and `m` is not effectively absent for `t` on `d`, else `0`.

### 6.2 Accrual on completion
Completions of `t` (excluding undone ones) are processed in chronological order. For completion `k` by member `doer` at day `D_k`, with the previous completion at day `D_{k-1}` (for the first completion: the task's creation day):

```
window W = [D_{k-1}, D_k)            // the period in which this "mess" accumulated
if W is empty: W = [D_k, D_k + 1)    // same-day completion: use that day
P_m = Σ_{d ∈ W} present_t(m, d)      for each member m
S   = Σ_m P_m

if S == 0:
    // fallback: nobody was (effectively) present – split equally among eligible members on D_k
    for m in E_t(D_k): debt_m += 1 / |E_t(D_k)|
else:
    for m: debt_m += P_m / S

credit_doer += 1
```

`balance_m(t) = credit_m − debt_m`.

Each completion is worth **1 unit** for rotation purposes (effort weights only matter for dirt levels and statistics; rotation is per task, so a weight would cancel out).

**Invariant:** the sum of balances over all members who ever participated is `0` after every completion. Must be asserted in tests.

### 6.3 Member leaves
When a membership ends (`left_at` set), its remaining balance per task `r` is redistributed equally among members eligible for the task on `left_at`:
`balance_x += r / n` for each remaining eligible member `x`, and the leaver's balance becomes 0. This preserves the zero-sum invariant among current members (the leaver's unpaid debt or surplus is shared).

### 6.4 Member joins
A new member simply starts with balance `0` and only accrues debt from `joined_at` on (via `present_t`). No reset or configuration is needed.

### 6.5 Next assignee
```
candidates = members eligible today who are NOT actually absent today
             (actual absence, not effective absence – you can't assign someone who is away)
if |candidates| > 1: remove the doer of the most recent completion of t
sort candidates by:
    1. balance ascending (most "owing" first)            -- compare with epsilon 1e-9
    2. date of their last completion of t ascending (never = earliest)
    3. joined_at ascending
    4. membership id ascending                           -- full determinism
next = candidates[0]  (or null if no candidates)
```
Consequences:
- **Taking over:** if B does A's turn, B gets the credit, A keeps the debt → A is next.
- **Variety:** the last doer is never assigned twice in a row (unless they are alone).
- **Absent assignee:** skipped while away, keeps their (low) balance, so they are first in line after returning.

### 6.6 Due date
- Recurring: `due = last_completion_day + I_t` (or `created_day + I_t` if never done). Completion-based, not calendar-based.
- A task is **overdue** when `today > due`.

### 6.7 One-off tasks
- No rotation, no balances; open to anyone. Typically used with effort points ("Altglas wegbringen, 2 Punkte, innerhalb 24 h").
- Disappear after completion (kept in history).

### 6.8 Floating point
Use `float64` with epsilon comparisons. Display balances rounded to 2 decimals. (If needed later, switch to `big.Rat` – keep the arithmetic behind small helper functions.)

### 6.9 Required test cases (table-driven, in `fairness_test.go`)
Use members A, B, C, D (joined in that order, all on day 0) unless stated otherwise. Task interval 7 days unless stated otherwise.

1. **Plain rotation:** 4 members, always the assignee completes → assignments cycle A, B, C, D, A, …
2. **Takeover:** A is next; B completes instead → next is **A**; B is not next.
3. **Last doer excluded:** construct a state where the last doer still has the lowest balance → the second-lowest is assigned.
4. **Weekly task, 3-week absence:** 2 members A, B. B completes on day 0. A absent `[1, 22)`. B completes on day 21.
   Window `[0, 21)`: A is effectively absent on days 8–20 (13 days) → `P_A = 8`, `P_B = 21`.
   Expected: `debt_A = 8/29`, `debt_B = 21/29`; balances after the day-21 completion (relative to before): `A −8/29`, `B +8/29`.
5. **4-weekly task, same 3-week absence:** `I = 28` → A is never effectively absent → debt split `0.5 / 0.5`.
6. **Join:** E joins on day 30 → E's balance is 0 on join; E only accrues debt from day 30; sum of balances stays 0.
7. **Leave:** A leaves with balance −0.75 → B, C, D each get −0.25; sum stays 0.
8. **Everyone effectively absent in a window:** fallback splits equally among eligible members on completion day.
9. **Retroactive absence:** inserting an absence that lies in the past changes balances exactly as if it had been known from the start (pure function of history).
10. **Single member:** always assigned, even though they were the last doer.
11. **Assignee currently absent:** skipped; after return they are next (lowest balance).
12. **Participants subset:** task restricted to A and B → C, D never accrue debt or get assigned.
13. **Undo:** an undone completion is ignored entirely.
14. **Invariant property test:** random histories (joins, leaves, absences, completions) → sum of balances is always ~0, and the output is deterministic.

---

## 7. Room dirt levels

Pure function in `packages/core` (display logic; inputs come from the API):

```
for each recurring, active task t in room r:
    p_t = (now − lastCompletion_t) / (I_t days)        // 0 = just cleaned, 1 = due, >1 overdue
    p_t = clamp(p_t, 0, 2)
dirt_r = Σ (effort_weight_t · p_t) / Σ effort_weight_t   // 0 if room has no tasks
```

Stages (constants, easy to tweak):

| Stage | Condition | Visual |
|---|---|---|
| 0 – sparkling | `dirt < 0.25` | occasional sparkle particles |
| 1 – normal | `dirt < 1.0` | clean room, no effects |
| 2 – dusty | `dirt < 1.5` | dust overlay, slow dust particles, a few items lying around |
| 3 – neglected | `dirt ≥ 1.5` | heavy dust, cobwebs, trash sprites, flies |

Also show an **overall flat score** (weighted mean over rooms) on the status board.

---

## 8. Effort points and shop

- Each task has `points` (default 0). On completion, points are awarded to the doer **if** `points_deadline_hours` is null **or** the completion happens within that many hours after the task became due (recurring) / was created (one-off).
- Awarded points → `points_ledger` entry (`reason = 'task'`). Undoing a completion reverses the entry.
- **Shop:** household members (any member; admins can delete) create `shop_items` (e.g. "Jemand kauft für mich ein", cost 5).
- **Buying** creates a `voucher` (`owned`) and a negative ledger entry. Insufficient balance → 409.
- **Redeeming** a voucher sets `redeemed` and shows it to all members as an open favor ("Gutschein eingelöst: X möchte, dass jemand für sie einkauft").
- **Fulfilling:** any other member marks it `fulfilled`. If `pay_fulfiller = true`, the fulfiller receives the item's cost as points (`voucher_fulfilled`); otherwise points are just spent.
- Owners may cancel an unredeemed voucher → refund.

---

## 9. Authentication and households

- **Email + password** (argon2id). Magic-link login is a later option (needs SMTP); keep the auth module open for it.
- **Two session transports**, same `sessions` table:
  - Web: `HttpOnly`, `Secure`, `SameSite=Lax` cookie.
  - Native (later): `Authorization: Bearer <token>`.
  - Middleware accepts either.
- CSRF protection for cookie-authenticated, state-changing requests (same-origin check via `Origin` / `Sec-Fetch-Site` header).
- **Onboarding:** first user creates a household (becomes admin) → generates **invite link** (`/join/<token>`, expiry + max uses) → others register/log in via the link and join → each creates a **character**.
- Roles: `admin` can manage rooms, tasks, shop items, invites, memberships (mark move-out); members can do everything else. Keep permissions simple.

---

## 10. API overview

REST under `/api/v1`, JSON, defined in `api/openapi.yaml` **before** implementing handlers. Errors use RFC 9457 problem details.

```
POST   /auth/register | /auth/login | /auth/logout
GET    /me

POST   /households                         create
GET    /households/{hid}                   overview incl. members, rooms
POST   /households/{hid}/invites           create invite
POST   /invites/{token}/accept
PATCH  /households/{hid}/members/{mid}     role, left_at (move-out)

GET/PUT /households/{hid}/members/{mid}/character

GET/POST          /households/{hid}/absences
PATCH/DELETE      /households/{hid}/absences/{aid}

GET/POST          /households/{hid}/rooms
PATCH/DELETE      /households/{hid}/rooms/{rid}

GET/POST          /households/{hid}/tasks              list incl. computed: due, overdue, nextAssignee, balances
GET/PATCH/DELETE  /households/{hid}/tasks/{tid}
POST              /households/{hid}/tasks/{tid}/complete     body: { doerId? } (default: me)
POST              /households/{hid}/completions/{cid}/undo   (doer or admin, within 24 h)
GET               /households/{hid}/completions              history, paginated

GET               /households/{hid}/stats              per member: completions, share, balances per task

GET/POST          /households/{hid}/shopping
PATCH/DELETE      /households/{hid}/shopping/{iid}     check/uncheck, edit

GET               /households/{hid}/points             balances + ledger
GET/POST          /households/{hid}/shop
PATCH/DELETE      /households/{hid}/shop/{sid}
POST              /households/{hid}/shop/{sid}/buy
POST              /households/{hid}/vouchers/{vid}/redeem | /fulfill | /cancel

POST/DELETE       /push/subscriptions
GET               /healthz
GET               /api/v1/ws?household={hid}     WebSocket
```

**WebSocket events** (server → client, JSON `{type, householdId, payload}`):
`task.completed`, `task.updated`, `completion.undone`, `absence.changed`, `member.changed`, `character.changed`, `shopping.changed`, `points.changed`, `voucher.changed`.
The client in `core` maps each event type to TanStack Query keys to invalidate. No business logic on the socket.

---

## 11. Pixel art, scene and screens

### 11.1 Style
- Logical resolution per room tile, e.g. **160 × 120 px**, integer-scaled (`roundPixels`, nearest-neighbor, `image-rendering: pixelated`).
- Pixel font for UI (e.g. *Pixelify Sans* or *Press Start 2P*, both OFL) and 9-slice pixel borders for panels/buttons.
- All sprites referenced via **keys in `assets/manifest.json`** (`"room.kitchen.base"`, `"dirt.overlay.2"`, `"char.hair.03"`…). Swapping the asset pack = replacing files + manifest, no code changes.
- Start with **generated placeholder sprites** (simple colored shapes are fine) so development is not blocked. Later: a paid pack (e.g. LimeZu Modern Interiors) or own art. **Do not commit paid assets to a public repo** – support loading an external asset folder via config.

### 11.2 Character editor
- Layers: body/skin tone, hair style + color, top, bottom, accessory (palette swaps where possible).
- Stored as `characters.config` JSON, e.g. `{ "skin": 2, "hair": { "style": 3, "color": "#7a4b2a" }, "top": 5, "bottom": 1, "accessory": null }`.
- Animations: idle, walk (4 directions), cleaning (broom), away (suitcase).

### 11.3 Screens
1. **Home ("Meine Aufgaben")** – the user's character at the top; list of tasks where they are the next assignee, sorted by due date; overdue highlighted; one-tap "Erledigt"; secondary list "Andere Aufgaben" where they can take over (shows who is assigned).
2. **WG / Status board** – the flat as a pixel scene: rooms side by side/grid with their dirt stage, characters walking around in rooms; **absent members shown outside** (bus stop with suitcase, return date bubble). Overall flat score.
3. **Room detail** – tap a room: its tasks, next assignee, last done, dirt level.
4. **Task editor** (admin) – title, room, recurring/one-off, interval, effort weight, points, points deadline, participants.
5. **Einkaufsliste** – add items, check off, checked items fade out after 24 h, recent items as quick suggestions.
6. **Shop & Punkte** – own balance, shop items, my vouchers, open favors (redeemed vouchers) to fulfill.
7. **Abwesenheiten** – add/edit own absence (start, end or open-ended, note).
8. **Statistik** – per member: completions per task, current balances (as "Vorsprung/Rückstand"), simple bar charts.
9. **Einstellungen** – profile, character, household (rooms, members, invites, move-out), notifications.

### 11.4 Room templates
Each template (kitchen, bathroom, living room, hallway, bedroom, balcony, generic) has a base background plus per-stage dirt overlays and particle presets. Households pick any number of rooms from templates and name them freely.

---

## 12. Notifications

- `notify.Notifier` interface in Go: `Notify(ctx, userID, Notification)`. Implementation now: **Web Push** (VAPID). Later: Expo push, same interface.
- Triggers (each user can toggle):
  - you are next for a task that becomes due today,
  - your task is overdue (once per day),
  - someone redeemed a voucher (favor available),
  - your voucher was fulfilled,
  - someone completed your assigned task (takeover).
- Scheduler: a simple in-process ticker (every 15 min) checks due/overdue state and records sent notifications to avoid duplicates (`notification_log` table).
- Note for README: Web Push on iOS requires the PWA to be **added to the home screen** (iOS ≥ 16.4).

---

## 13. Docker, local development, CI

### 13.1 Production image (`docker/Dockerfile`)
Multi-stage:
1. `node` stage: `pnpm install --frozen-lockfile` → build `apps/web`.
2. `golang` stage: `go build` with `CGO_ENABLED=0`; copy web build into `internal/web/dist` and embed via `go:embed`.
3. Runtime: `gcr.io/distroless/static` (or `alpine`), non-root user, single binary.

Result: **one app container** serving `/api/*`, `/api/v1/ws` and the PWA static files on one port.

### 13.2 `compose.yaml` (host-independent)
- Services: `app` (image `ghcr.io/<owner>/roomies:latest` or `build: .`), `db` (`postgres:17-alpine`, named volume, healthcheck).
- `app` binds to `127.0.0.1:${APP_PORT:-8080}` so the existing reverse proxy can forward to it; nothing else exposed.
- Migrations run automatically on app start.
- Config via `.env` (commit `.env.example`):
  ```
  APP_PORT=8080
  APP_BASE_URL=http://localhost:8080
  DATABASE_URL=postgres://roomies:roomies@db:5432/roomies?sslmode=disable
  SESSION_SECRET=change-me
  VAPID_PUBLIC_KEY=
  VAPID_PRIVATE_KEY=
  VAPID_SUBJECT=mailto:admin@example.com
  ASSET_DIR=            # optional external asset folder
  ```
- `make vapid` generates VAPID keys (via a tiny Go subcommand `server gen-vapid`).

### 13.3 Development (`compose.dev.yaml`)
Goal: **nothing besides Docker needs to be installed on the host.**
- `db`: Postgres with exposed port for DB tools.
- `backend`: Go image with `air` for hot reload, source mounted.
- `web`: Node image running the Vite dev server, source mounted, proxies `/api` to `backend`.
- `gen`: one-off container for code generation (`sqlc generate`, `oapi-codegen`, `openapi-typescript`).
- `Makefile` targets: `dev`, `down`, `gen`, `test`, `lint`, `migrate-new name=…`, `seed`.
- `make seed` creates a demo household (4 members, rooms, tasks, some history incl. an absence) for local testing.

### 13.4 CI (`.github/workflows/`)
- `ci.yaml` (on push/PR): Go vet + `golangci-lint` + `go test ./...` (with Postgres service), `pnpm lint`, `pnpm test`, check that generated code is up to date.
- `image.yaml` (later, on tag/main): build and push the image to **GitHub Container Registry (`ghcr.io`)** using the built-in `GITHUB_TOKEN` – no Docker Hub account needed. Optionally multi-arch (`linux/amd64,linux/arm64`).
- Deployment on the VPS: copy `compose.yaml` + `.env`, then `docker compose pull && docker compose up -d`.

---

## 14. Milestones

Each milestone ends with passing tests and a runnable `make dev`.

| # | Milestone | Content |
|---|---|---|
| M0 | Skeleton | Monorepo, Go module, OpenAPI pipeline (Go + TS generation), sqlc, goose, compose (dev + prod), Makefile, CI with lint/test, `/healthz`, empty PWA shell with i18n and pixel font |
| M1 | Auth & household | Register/login (cookie + bearer), households, invites, memberships, move-out, basic character editor with placeholder sprites |
| M2 | **Fairness engine** | `internal/fairness` with all test cases from §6.9 (implement and test **before** wiring it to the API) |
| M3 | Tasks & rooms | Rooms, tasks, completions, undo, absences, next assignee, due/overdue, Home screen, task editor, room detail, stats |
| M4 | Realtime & shopping | WebSocket hub + client cache invalidation, shopping list |
| M5 | Pixel scene | `SceneModel`, PixiJS renderer, room templates, dirt stages + particles, status board with present/absent characters |
| M6 | Points & shop | Points awarding with deadline, ledger, shop items, vouchers (buy/redeem/fulfill/cancel) |
| M7 | Notifications & PWA polish | Web Push, scheduler, install prompt, offline shell, loading/empty/error states |
| M8 | Deployment | Image build in GitHub Actions → GHCR, production compose docs in README |

---

## 15. Quality requirements

- **Fairness and dirt logic are pure functions with extensive tests**; the fairness engine has the property-based invariant test.
- Every API endpoint has at least one handler test; integration tests run against real Postgres.
- Authorization checks: a user may only access households they are a member of (test this explicitly).
- `packages/core` / `packages/scene` lint rules forbid DOM usage (CI fails otherwise).
- Mobile-first UI; usable one-handed; touch targets ≥ 44 px.
- No secrets in the repo; `.env` in `.gitignore`.

---

## 16. Decisions already made (do not revisit without asking)

- Go backend, PostgreSQL, everything in Docker; dev also via Docker.
- PWA now, React Native (Expo) later – shared `api`, `core`, `scene`, `i18n` packages.
- Self-hosted; reverse proxy and TLS exist outside of this project.
- Rooms are configurable from templates (not a fixed floor plan).
- Placeholder sprites first; asset pack swappable via manifest.
- Email + password login, invite link to join a household.
- Rotation per task via the balance model in §6, including the interval-based absence grace period.
- Effort points are a separate currency from rotation balances.

## 17. Open questions (ask the user if they become relevant)

- Should fulfilled vouchers pay the fulfiller by default (`pay_fulfiller`)? Current default: yes.
- Should there be weekly summaries (e.g. "Putz-Bericht" push on Sundays)?
- Should completions require a photo or confirmation by others? (Currently: no.)
