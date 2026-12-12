# Handover 002 – Production Readiness

| | |
|---|---|
| **Handover** | 002 |
| **Date** | 2026-12-12 |
| **Builds on** | Handover 001, report `docs/reports/001-report.md` |
| **Goal** | Make Roomies safe to deploy on the internet for an alpha test: complete account management, abuse protection, security hardening, a clean deployment setup and PWA best practices |

## 0. Notes for this handover

- Branch `handover/002-production-readiness` from `develop`.
- `CLAUDE.md` has an uncommitted change in the working tree (new environment rules). Commit it as the **first** commit on the handover branch (`docs: update working rules`), unchanged.
- Work through the milestones in §11 in order.
- Fixed decisions are in §12. Final report: `docs/reports/002-report.md`. In the report, also include the result of the security review from M8 (what was checked, what was found, what was fixed).

## 1. Context

The app will be deployed on an existing VPS. A reverse proxy with TLS already runs there and forwards to the app container; it is not part of this project. There is **no mail server yet** and none will be set up for now. Everything that will later use e-mail must already exist in its final form, with a temporary delivery path that can be removed easily (§5).

---

## 2. M1 – Local toolchain

`CLAUDE.md` now says: build, test and lint with the host's Go and Node; only databases run in Docker; the production image and `make e2e` are built once at the end of a handover. Adapt the repo to this:

- **Go tools via `go tool`** (tool directives in `backend/go.mod`): `air`, `sqlc`, `oapi-codegen`, `goose`, `golangci-lint` (or run golangci-lint via `go run` with a pinned version if `go tool` is impractical). Nothing is installed globally.
- **pnpm via corepack** (`packageManager` is already set). The Makefile prints a hint if `pnpm` is missing (`corepack enable`).
- `compose.dev.yaml` only contains Postgres (keep the named volume and the `127.0.0.1` port binding). Remove the dev containers for backend, web and the tool containers, and remove `docker/Dockerfile.dev` if nothing uses it anymore.
- Makefile:
  - `make dev` starts Postgres in Docker, then backend (`air`) and Vite locally in parallel; Ctrl+C stops both.
  - `make test`, `make lint`, `make gen`, `make check-gen`, `make seed`, `make vapid`, `make sprites`, `make migrate-new` run locally.
  - Go integration tests use the dev Postgres via `TEST_DATABASE_URL` when set (one database per test package or schema, as today), falling back to testcontainers otherwise.
  - `make e2e` and `make build` stay Docker-based. `make build` builds only for the host architecture.
  - New `make docker-clean`: removes dangling images and the build cache of this project's dedicated buildx builder only.
- Update the README and the commands list in `CLAUDE.md` (the commands section is the only part of `CLAUDE.md` you may change).

## 3. M2 – No retroactive balance changes from settings

Rule: **changing the configuration of a task must never change past balances.** Only new facts (a completion, an absence, a move-in/out, including ones entered after the fact) may change balances.

Currently, changing a task's participants applies to its whole history (decision in report 001). Also the interval `I_t` is used for the absence grace period of all past days. Fix both:

- Store fairness-relevant task settings **with an effective date** (household calendar day): participants and `interval_days`. Suggested: `task_participant_periods (task_id, membership_id, valid_from, valid_to)` and `task_interval_periods (task_id, interval_days, valid_from, valid_to)`, or one `task_settings_history` table – choose what fits the code.
- A change made today takes effect today. The engine uses, for every day `d`, the participants and the interval valid on `d`.
- Migration: existing settings become periods starting at the task's creation day.
- Add fairness test cases: participant removed on day X → no change to balances from completions whose windows end before X; interval changed → grace period of past absences unchanged; property test still holds (zero-sum, determinism).
- Effort points stay as they are: completing a recurring task several times in a row earns points each time. This is intended.

## 4. M3 – Account management

Make user accounts complete and production-grade. Household roles (`admin`/`member`) stay as they are.

### 4.1 Registration
- Fields as today (email, password, display name). Add `email_verified_at timestamptz NULL` to `users` for later e-mail verification (not used yet).
- Config `REGISTRATION_MODE`:
  - `open` (default): anybody can register.
  - `invite`: registration only together with a valid household invite token (the join flow), plus the very first user of an empty instance.
- Registration is rate-limited (§6).

### 4.2 Password policy
- 10–200 characters (as today), no composition rules.
- Reject passwords from an embedded list of common passwords (about 10,000 entries, from a source with a permissive license; note the source in the code) and passwords that contain the e-mail's local part or the display name (case-insensitive, if those are at least 4 characters long).
- Same rules for registration, password change and reset. Errors are specific (`password_too_short`, `password_too_common`, …) and translated in the UI.

### 4.3 Sessions
- Add `last_used_at` (updated at most once per 5 minutes per session) and `user_agent` (shortened, e.g. "Safari on iPhone") to `sessions`.
- Session lifetime: 90 days absolute (as today) **and** 30 days idle timeout.
- When HTTPS is used, the cookie is named `__Host-roomies_session` (`Secure`, `Path=/`, no `Domain`); on plain-HTTP localhost keep the current name.
- Settings screen "Geräte": list own sessions (device, created, last used, "dieses Gerät"), log out a single session, "Auf allen anderen Geräten abmelden".

### 4.4 Change password
- Requires the current password. Afterwards all **other** sessions are revoked; the current session gets a new token.

### 4.5 Change e-mail
- Requires the current password. No verification yet (later via mail). Uniqueness as today.

### 4.6 Forgotten password
- Implement the complete token-based reset flow now:
  - `password_reset_tokens (id, user_id, token_hash, created_at, expires_at, used_at)`; tokens are hashed like session tokens, single use; a new token invalidates older ones for the same user.
  - Page `/reset/:token`: set a new password (policy from §4.2). On success: token used, **all** sessions of the user revoked, user is logged in on this device.
  - Endpoints: `POST /auth/password-reset/request` (email), `GET /auth/password-reset/{token}` (valid?), `POST /auth/password-reset/{token}` (new password).
- **Delivery** is behind an interface (`ResetDelivery`), selected by config `PASSWORD_RESET_DELIVERY`:
  - `admin` (now): `request` does not send anything. The login screen has a "Passwort vergessen?" link to a page explaining: "Wende dich an die Person, die Roomies für euch betreibt. Sie kann dir einen Link zum Zurücksetzen erstellen." The request endpoint answers `202` regardless.
  - `email` (later): sends the link by mail. Only define the interface and a stub; no SMTP code now.
  - The frontend learns the mode from a public `GET /api/v1/config` (also returns `registrationMode`).
- Responses never reveal whether an e-mail address exists.

### 4.7 Delete account
- Requires the current password. Effect:
  - all memberships end today (same as moving out, including the balance redistribution),
  - the user row is anonymized, not deleted, so household history stays consistent: random unusable e-mail, display name "Ehemaliges Mitglied", password hash cleared, character removed,
  - sessions, push subscriptions and reset tokens are deleted,
  - point balances are forfeited (ledger entry `adjustment`).
- If the user is the last admin of a household with other active members: refuse with a clear error (they must make someone else admin first). If they are the only member: the household is deleted.

### 4.8 Data export
- `GET /me/export`: JSON with the user's own data (profile, memberships, character, completions, absences, points ledger, vouchers, shopping items added). Button in settings.

### 4.9 UI
- Settings → "Konto": display name, e-mail, password, devices, export, delete account (with confirmation dialog).
- All new texts in `de.json`.

## 5. M4 – Temporary instance admin (alpha only)

For the alpha there is no mail, so the operator must be able to help users. This is a **temporary** feature and must be removable by deleting one package and one subcommand.

- Implement it as **CLI subcommands of the server binary** in a separate package `internal/adminops`. No HTTP endpoints, no admin UI, no new privileges in the API.
  ```
  docker compose exec app /server admin reset-link <email>     # prints a reset URL, valid 24 h
  docker compose exec app /server admin revoke-sessions <email>
  docker compose exec app /server admin list-users             # email, name, created, last login, households
  ```
- `reset-link` uses the same token table and flow as §4.6 (only the lifetime differs).
- Every admin action is written to the audit log (§7.5).
- Document it in the README under "Alpha operations" with a note that it will be removed once mail exists.

## 6. M5 – Abuse protection

### 6.1 Client IP
- Config `TRUSTED_PROXIES` (comma-separated CIDRs, default empty). Only if the direct peer is in this list, the client IP is taken from `X-Forwarded-For` (the right-most address that is not a trusted proxy). Otherwise the peer address is used.
- Document a typical value for "reverse proxy on the Docker host" (the Docker bridge network) in the README and `.env.example`.

### 6.2 Rate limits
Store counters in Postgres (survives restarts, single instance is fine), with a cleanup job.

| What | Key | Limit |
|---|---|---|
| Failed logins | account (normalized e-mail, also for unknown addresses) | after 5 failures within 15 min: lock with exponential backoff (1, 2, 4 … max 15 min) |
| Failed logins | client IP | 20 per 15 min |
| Registration | client IP | 5 per hour |
| Password reset request / reset page / invite lookup and accept | client IP | 10 per 15 min |
| Any API request | session (or IP without session) | generous, e.g. 300 per minute |

- Exceeded limits answer `429` with `Retry-After` and a problem type. The response for a locked account must look the same whether the account exists or not.
- A successful login resets the account counter.
- The UI shows a translated message with the waiting time.
- Values are constants in one place.

## 7. M6 – Security hardening

### 7.1 Configuration and secrets
- In production (`APP_ENV=production`, the default), refuse to start if `SESSION_SECRET` is shorter than 32 bytes or equals the example value, independent of the URL scheme.
- Support `<NAME>_FILE` for all secrets (`SESSION_SECRET`, `VAPID_PRIVATE_KEY`, `DATABASE_URL`, `POSTGRES_PASSWORD` in compose) so Docker secrets can be used later. Plain env vars keep working.
- Secrets are never baked into the image: no `ENV`/`ARG` with secrets in the Dockerfile. Add a CI check that fails if the built image's config contains environment variables other than an allow-list (e.g. `PATH`, `SSL_CERT_FILE`).
- Never log secrets, passwords, tokens or full request bodies.

### 7.2 Development-only code
- The seed package (demo users with a public password) must not be part of the production binary: move it behind a build tag `dev`; `make seed` builds with `-tags dev`. The production binary has no `seed` subcommand.
- Keep the existing production refusal as a second safeguard.

### 7.3 HTTP
- Security headers for all responses:
  - `Content-Security-Policy`: `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none'`. Relax only where needed and justify it in the report (e.g. inline styles from React `style` props need `style-src 'unsafe-inline'`). PixiJS v8 must work without `unsafe-eval` (import `pixi.js/unsafe-eval` if required). Verify in the browser that there are no CSP violations.
  - `Strict-Transport-Security: max-age=31536000` when `APP_BASE_URL` is https.
  - `Permissions-Policy` disabling unused features (camera, microphone, geolocation, …).
  - `Cross-Origin-Opener-Policy: same-origin`.
  - Keep the existing headers.
- `http.Server`: add `ReadTimeout` and `WriteTimeout` suitable for API requests without breaking WebSockets (test it), and `MaxHeaderBytes`.
- The `/healthz` response contains no internal details.

### 7.4 Dependencies and supply chain
- `govulncheck` and `pnpm audit --prod --audit-level=high` in CI.
- Dependabot for `gomod`, `npm`, `github-actions` and `docker`, grouped and weekly.
- Image workflow: scan the image with Trivy (fail on HIGH/CRITICAL with available fix) before pushing.

### 7.5 Audit log
- Table `audit_log (id, at, user_id NULL, action, ip, details jsonb)` for: login success/failure, lockout, logout everywhere, password change, password reset (requested/used), e-mail change, account deletion, admin CLI actions, role changes, move-outs.
- Keep 180 days, then delete. Not exposed in the UI yet.

## 8. M7 – Deployment setup

- `compose.yaml`:
  - No default passwords: `POSTGRES_PASSWORD` is required (`${POSTGRES_PASSWORD:?…}`); `DATABASE_URL` is built from it inside the compose file, so the password is set only once.
  - Postgres has no published port. App binds to `127.0.0.1:${APP_PORT}` as today.
  - Add a **backup service** (`postgres:17-alpine` running `pg_dump` daily via a small loop or cron) writing compressed dumps to a host folder (`BACKUP_DIR`), keeping 14 days. Document restore in the README and test the restore once in the e2e/integration setup or manually (report it).
  - Log rotation for all services (`json-file` with `max-size`/`max-file`).
  - Resource limits are optional; skip unless trivial.
- `.env.example`: all variables documented, secrets empty with generation commands, a comment to `chmod 600 .env`.
- README "Deployment" as a short runbook: prerequisites, first start, required reverse proxy settings (forward `Host`, `X-Forwarded-For`, `X-Forwarded-Proto`; WebSocket upgrade for `/api/v1/ws`; set `TRUSTED_PROXIES`), updating, backup and restore, alpha operations (§5), and a pre-launch checklist.
- `.dockerignore`: also exclude `.github`, `e2e`, `docs`, `*.md` (except what the build needs), `test-results`, `coverage`.

## 9. M8 – PWA best practices and security review

### 9.1 PWA
Current state: manifest with name, icons 192/512 and maskable 512, apple-touch-icon 180, service worker via `injectManifest`, `registerType: 'autoUpdate'`. Complete it:

- **Manifest:** add `id: "/"`, `scope: "/"`, `display_override: ["standalone"]`, `categories: ["lifestyle", "productivity"]`, `shortcuts` (Meine Aufgaben, Einkaufsliste, with 96 px icons), and `screenshots` (at least one `form_factor: "narrow"` 1080×1920-ish and one `"wide"`) for the richer install dialog on Android/desktop. Generate screenshots from the seeded demo with Playwright (tooling script, output committed).
- **Icons:** maskable icon also in 192 px; a monochrome icon (`purpose: "monochrome"`) for Android themed icons; `favicon.ico` (16/32/48) and `favicon.svg`. Pixel icons are scaled with nearest neighbor, so they stay crisp at every size. Extend `make sprites` to generate all of them.
- **iOS:** `apple-mobile-web-app-title`, splash screens (`apple-touch-startup-image`) for current iPhone sizes, generated by the same tooling. Keep `black-translucent` and the existing safe-area handling; check notch and home-indicator areas on all screens.
- **Serving:** `manifest.webmanifest` with `Content-Type: application/manifest+json` (Go's MIME table does not know `.webmanifest`); service worker file always with `Cache-Control: no-cache`.
- **Updates:** replace the silent auto-reload with a prompt ("Neue Version verfügbar – Neu laden"), so nobody loses input in a form. Check for updates when the app comes back to the foreground.
- **Orientation:** `portrait` is fine for phones; make sure the layout still works on tablets and desktop (it must not look broken in a wide window).
- **App badge:** set the app icon badge (`navigator.setAppBadge`) to the number of own due/overdue tasks when the app is open and when a push arrives; clear it when there are none. Feature-detect.
- **Checks:** add a Playwright test that validates the manifest (required fields, all icon files exist with the declared sizes and types) and that the service worker registers. Check installability manually in Chromium DevTools (Application panel) and describe the result in the report.

### 9.2 Security review
After M1–M7, review the whole codebase against the OWASP ASVS level 1 areas relevant to this app (authentication, session management, access control, input validation, error handling and logging, data protection, configuration). Fix what is small; list everything else in the report with a severity. Specifically confirm:
- no secrets in git history or in the image,
- every household-scoped endpoint checks membership (the existing isolation test also covers all new endpoints),
- no user enumeration beyond the unavoidable `email_taken` on registration,
- all new endpoints have handler tests.

## 10. Testing

- Unit and handler tests for every new endpoint and rule (rate limits with an injectable clock, password policy, reset token lifecycle, session revocation, account deletion effects including balance redistribution).
- Fairness tests from §3.
- E2E (once at the end): register → change password → log out everywhere; forgotten-password page in `admin` mode; reset via a link created by the CLI; locked login after repeated failures; CSP has no violations on all main screens; manifest test.

## 11. Milestones

| # | Milestone | Content |
|---|---|---|
| M1 | Local toolchain | §2 |
| M2 | Fairness without retroactive setting changes | §3 |
| M3 | Account management | §4 |
| M4 | Temporary instance admin | §5 |
| M5 | Abuse protection | §6 |
| M6 | Security hardening | §7 |
| M7 | Deployment setup | §8 |
| M8 | PWA best practices and security review | §9 |

## 12. Decisions (do not revisit without asking)

- Completing a recurring task several times in a row earns points every time.
- Task setting changes never alter past balances; new facts (also entered after the fact) may.
- No mail server for now. Password reset is complete, delivery is temporarily done by the operator via CLI.
- The instance admin exists only as CLI subcommands and will be removed later. There is no admin role in the app beyond the existing household roles.
- Household roles `admin`/`member` stay unchanged.
- No e-mail verification yet; the column exists for later.
- Reverse proxy and TLS are outside this project.

## 13. Open questions (ask if they become relevant)

- Should `REGISTRATION_MODE` default to `invite` for the alpha deployment? (Default in code: `open`; the operator sets it in `.env`.)
- Imprint and privacy policy pages are not part of this handover; they are only needed if the instance becomes public beyond the WG.
