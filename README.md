# go-crud-backend-htmx

A GitHub template for a Go web application: a `net/http` server, cookie-session
auth, a server-rendered HTMX frontend, a JSON API, Postgres with migrations, and
a dockerized Playwright integration suite — wired together and passing.

There is **no domain logic**. Accounts and sessions exist because almost every
app needs them and they exercise every layer of the stack end to end. Everything
else is yours to build.

## Getting started

1. Click **Use this template** → **Create a new repository**, then clone it.
2. Rebrand the clone — open it with Claude Code and say *"set up this project"*,
   or work through the **First run: brand this template** section of
   [`CLAUDE.md`](CLAUDE.md) by hand.
3. Run it:

   ```bash
   cp .env.example .env
   script/server
   ```

Then open <http://localhost:8080> and create an account — a successful signup
redirects you to `/home`, rendered from your session cookie.

Step 2 matters: a fresh clone still carries this skeleton's module path
(`github.com/ndemco/go-crud-backend-htmx`), the placeholder page title `App`,
and this repo's Docker image name. The checklist renames all of them in the
right order and ends with a verification step. Do it before writing features —
renaming a Go module gets more disruptive with every import you add.

## Running and testing

Requires Docker with Compose. A local Go 1.26+ toolchain is only needed for
`go build` / `go vet` — the stack itself builds inside Docker.

```bash
script/server            # tear down, build, run the full stack (postgres + migrate + api)
script/build             # build images only, no cache
script/test              # full dockerized integration suite
go build ./... && go vet ./...
```

Every `script/server` run starts from an **empty database**: Postgres has no
persistent volume, so migrations re-run from scratch each time.

`script/test` stands up `compose.yml` (postgres, migrate, api), waits for `api`
to report healthy, then stands up `compose.test.yml` — a MockServer for stubbing
third-party APIs, plus the Playwright runner — on the same Docker network and
runs the suite. Tests live in `integration-test/tests/` and run against the real
stack, not against mocks of our own code. MockServer is scaffolding kept ready
for your first outbound integration; its base URL reaches tests as
`process.env.MOCKSERVER_URL`, and nothing uses it yet.

## What's included

- **HTTP** — the standard library. Routing uses Go 1.22+ `http.ServeMux`
  patterns (`"POST /v1/signup"`, `"GET /v1/thing/{id}"` with
  `r.PathValue("id")`). No framework, no router dependency.
- **`internal/httpx`** — helpers handlers share: `WriteJSON` / `Error` /
  `WriteHTML`; `Decode`, which picks JSON or form decoding from `Content-Type`
  and then validates, so one handler can serve both the JSON API and an HTMX
  form post; `DecodeJSON`; `Chain` for middleware; and `Log` + `Recover`
  middleware.
- **Validation** — [go-playground/validator](https://github.com/go-playground/validator)
  struct tags, with [go-playground/form](https://github.com/go-playground/form)
  binding form-encoded bodies.
- **Auth** — bcrypt password hashing. A session is an `HttpOnly` cookie holding
  a random token, and only its SHA-256 hash is stored, so a leaked `session`
  row can't be replayed as a live session. The `Secure` flag follows `APP_ENV`
  (`production` → on); sessions last 30 days. Two route guards are provided:
  `RequireAuth` returns a JSON `401`, and `RequireAuthRedirect(path)` sends a
  `302` — or a `204` with an `HX-Redirect` header for htmx requests, which
  follow a `302` instead of navigating. Both put the account on the request
  context for `auth.AccountFromContext`.
- **Templates** — `cmd/api/templates.go` builds one `html/template` set per
  page (`base.html` plus that page's file), so pages can reuse block names like
  `"content"` without colliding in a shared namespace. Each render executes
  into a buffer first, so a template error halfway through still returns a 500
  rather than a half-written page.
- **Database** — Postgres via [pgx](https://github.com/jackc/pgx) (`pgxpool`),
  migrations via golang-migrate in `db/migrations/`. Two tables ship: `account`
  and `session`.

### Routes

| Route | Auth | Notes |
| --- | --- | --- |
| `GET /healthz` | — | `{"status":"ok"}`; backs the Compose healthcheck |
| `GET /{$}` | — | signup page (`{$}` matches the root path only) |
| `POST /v1/signup` | — | JSON **or** HTMX form post; `201` + session cookie |
| `POST /v1/login` | — | JSON only |
| `POST /v1/logout` | — | deletes the session row, clears the cookie |
| `GET /v1/me` | `RequireAuth` | the current account as JSON |
| `GET /home` | `RequireAuthRedirect` | server-rendered page |

## Layout

```
cmd/api/              CRUD API + web frontend binary (app wiring, routes, templates)
internal/
  auth/               sign-up, login, sessions, password hashing, route guards
  config/             environment-variable config
  httpx/              shared handler helpers and middleware
  store/              pgx pool and data access
web/templates/        base.html + one file per page
web/static/           static-asset directory (empty; no route mounts it yet)
db/migrations/        golang-migrate SQL, numbered NNNNNN_description.{up,down}.sql
integration-test/     Playwright suite, run via script/test
script/               server, build, test
```

Single module, single repo. Additional binaries go in `cmd/<name>` and share
`internal/`; the `Dockerfile` takes a `SERVICE` build arg naming which `cmd/`
directory to build.

## Configuration

Copy `.env.example` to `.env`. Every `DB_*` var also has a default in
`compose.yml`.

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listen port |
| `APP_ENV` | `local` | `production` turns on the `Secure` cookie flag |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` | `postgres` | Compose Postgres credentials |
| `DATABASE_URL` | derived from `DB_*` | full connection string; overrides the rest |

> `${VAR:-default}` substitutes on *empty* as well as unset, so leaving
> `DB_NAME=` blank in `.env` makes each service fall through to its own default
> independently. Keep those defaults consistent across the `postgres`, `migrate`
> and `api` services, or `migrate` exits 1 against a database that doesn't exist.

## Not included

- No domain logic or example CRUD resource — auth is the only vertical slice.
- No Go unit tests; coverage is the integration suite.
- No CI workflow. `script/test` is what CI would run.
- No login page or logout button. `POST /v1/login` is JSON-only and has no
  template; signup is the only HTMX form.
- No CSRF protection, rate limiting, or graceful shutdown.
- Nothing serves `web/static/`. The `Dockerfile` copies `web/` into the image,
  but no route mounts the directory — add an `http.FileServer` when you need
  assets.
- htmx loads from `unpkg.com` in `base.html` rather than being vendored.

`CLAUDE.md` carries the conventions this skeleton was written to, if you want
them; nothing in the code depends on keeping them.
