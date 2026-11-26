# Go CRUD Backend + HTMX Frontend

A skeleton for a Go web application: an HTTP server, cookie-session auth, a
server-rendered (HTMX) frontend, a CRUD JSON API, and a dockerized integration
test suite. There is no domain logic yet — this is the starting point to build
one on.

## First run: brand this template

This repo is a GitHub template, so a fresh clone still carries the skeleton's
placeholder identity. Work through this section when the user asks to set up,
rename, brand or "productionize" the project — and also raise it unprompted if
they start real feature work while the placeholders are still in place, since
renaming the module gets more disruptive the more code exists.

**Settle two values before editing anything:**

- **Module path** — e.g. `github.com/acme/widget-api`. Derive a suggestion from
  `git remote get-url origin`; fall back to the directory name. **Confirm it
  with the user rather than guessing** — it needs the real GitHub owner, and a
  wrong value has to be undone across every import.
- **Display name** — the human-readable name for HTML `<title>` text, e.g.
  `Widget`. Usually a prettified form of the repo name.

Then apply all of the following. The shell snippets assume BSD `sed` (macOS);
on GNU/Linux drop the `''` after `-i`.

**1. Module path** — `go.mod` plus every import in `cmd/` and `internal/`:

```bash
OLD=$(go list -m)
NEW=github.com/<owner>/<repo>
go mod edit -module "$NEW"
grep -rl "$OLD" --include='*.go' . | xargs sed -i '' "s|$OLD|$NEW|g"
```

**2. Page titles** — the placeholder is the bare word `App`, in three title
blocks:

```bash
sed -i '' 's|{{block "title" .}}App{{end}}|{{block "title" .}}<Display Name>{{end}}|' web/templates/base.html
sed -i '' 's|- App{{end}}|- <Display Name>{{end}}|' web/templates/signup.html web/templates/home.html
```

**3. Compose image name** — `compose.yml` builds `image:
go-crud-backend-htmx-api`. Rename it after the project, keeping a suffix that
names the binary (`<project>-api`), so images from unrelated projects don't
collide in the local Docker image list. Don't double the suffix if the repo name
already ends in `-api` — `widget-api` becomes `widget-api`, not
`widget-api-api`.

**4. Database name** (optional — `postgres` is a fine default). If you change
it, change it in *all five* places or the stack won't start:

```bash
sed -i '' 's|${DB_NAME:-postgres}|${DB_NAME:-<db_name>}|g' compose.yml compose.test.yml
sed -i '' 's|^DB_NAME=postgres$|DB_NAME=<db_name>|' .env.example
```

That covers `POSTGRES_DB`, the `migrate` service's `-database` URL and the
`api` service's `DATABASE_URL` (all in `compose.yml`), the Playwright runner's
`DB_NAME` (`compose.test.yml`), and `.env.example`. See the warning under
[Running locally](#running-locally) about why these defaults must agree:
`${VAR:-default}` substitutes on *empty* as well as unset, so a half-renamed
set fails as `migrate` exiting 1 against a database that doesn't exist.

**5. Housekeeping**

- `integration-test/package.json` — update `description` (and `name` if you
  want it project-specific).
- This file — rewrite the `#` heading and the intro paragraph above to describe
  the actual project, and **delete this entire "First run" section**. It is
  one-time scaffolding; everything below it stays.
- `README.md` currently describes the *template*, not your project. Replace
  it wholesale with a README for what you're actually building; don't try to
  edit the template's one into shape.

**6. Verify** — all three must pass before calling the rebrand done:

```bash
cp .env.example .env     # if you don't have one yet
go build ./... && go vet ./...
script/test
```

Leave the rest of the skeleton alone while branding: `internal/httpx`,
`internal/auth`, `internal/store`, the two migrations and the integration-test
conventions are all deliberately generic and carry no placeholder names.

## Stack

- **Language:** Go
- **HTTP:** the standard library's `net/http`. Routing uses Go 1.22+
  `http.ServeMux` patterns (`"POST /v1/signup"`, `"GET /v1/thing/{id}"` with
  `r.PathValue("id")`). Note that `"GET /{$}"` matches the root path *only* — a
  bare `"GET /"` is a catch-all that swallows every unmatched request.
- **Shared handler helpers:** `internal/httpx` — JSON responses, request
  decoding + validation, middleware chaining, panic recovery, request logging.
  Prefer adding to it over reaching for a web framework.
- **Validation:** [go-playground/validator](https://github.com/go-playground/validator)
  via `validate:"..."` struct tags, and
  [go-playground/form](https://github.com/go-playground/form) to bind
  form-encoded bodies. `httpx.Decode` picks JSON or form based on
  `Content-Type`, so one handler serves both the JSON API and an HTMX form
  post; `httpx.DecodeJSON` is the JSON-only variant.
- **Frontend:** server-rendered HTML via HTMX (no React/Svelte/Angular)
- **Database:** PostgreSQL via [pgx](https://github.com/jackc/pgx), migrations
  via golang-migrate
- **Local runtime:** Docker Compose

Keep the dependency list short. The whole point of `internal/httpx` is that the
handful of conveniences a framework would provide are cheaper to own outright
than to inherit a large transitive tree for.

### Rendering HTML

Don't parse every template into one shared namespace — repeated block names
(`{{define "content"}}` in every page) collide. `cmd/api/templates.go` builds
one `html/template.Template` set per page instead, each containing only
`base.html` plus that page's own file, and renders to the
`http.ResponseWriter`. Templates are executed into a buffer first so a failure
partway through can still return a 500 rather than a half-written page.

### Auth

A session is an `HttpOnly` cookie holding a random token; only its SHA-256 hash
is stored, so a leaked `session` row can't be replayed as a live session. Two
guards wrap protected routes, and picking the right one matters:

- `Service.RequireAuth` — for JSON API routes. An unauthenticated request gets
  a 401 with an error body.
- `Service.RequireAuthRedirect("/")` — for server-rendered page routes. A
  browser gets a 302; an htmx request (`HX-Request: true`) gets a 204 with an
  `HX-Redirect` header, because htmx *follows* a 302 and swaps the target
  page's body into the current one instead of navigating.

Both put the account on the request context — read it with
`auth.AccountFromContext(r.Context())`.

## Layout

- `cmd/api` — CRUD API + web frontend binary
- `internal/` — shared packages (auth, config, httpx, store), not importable
  outside this module
- `web/templates`, `web/static` — server-rendered templates (rendered by
  `cmd/api`) and a static-asset directory that no route mounts yet; add an
  `http.FileServer` when you need one
- `db/migrations` — golang-migrate SQL migrations, numbered sequentially
  (`NNNNNN_description.up.sql` / `.down.sql`)
- `integration-test` — Playwright integration tests, run against the dockerized
  stack via `script/test`

This is a single monorepo/module. Additional binaries go in `cmd/<name>` and
share `internal/` packages; the `Dockerfile` takes a `SERVICE` build arg
naming which `cmd/` directory to build.

## Running locally

```
script/server        # tears down existing containers, builds, runs full stack (postgres + migrate + api)
script/build         # build images only, no cache
```

Every `script/server` run starts from a fresh database — Postgres has no
persistent volume, and migrations re-run from scratch each time. Don't add a
volume back without discussing it; that behavior is intentional.

Copy `.env.example` to `.env` to configure locally. Note that every `DB_*` var
has a default in `compose.yml`, and `${VAR:-default}` substitutes on *empty* as
well as unset — so leaving `DB_NAME=` blank in `.env` means each service falls
through to its own default. Keep those defaults consistent across the
`postgres`, `migrate` and `api` services, or migrate will connect to a database
that doesn't exist.

## Integration tests

Integration tests live in `integration-test/` and run in a dockerized
Playwright environment against the real stack, not against mocks of our own
code. `script/test` stands up `compose.yml` (postgres, migrate, api), waits for
`api` to report healthy, then stands up `compose.test.yml` (a MockServer
instance for stubbing third-party APIs, plus the Playwright runner) on the same
Docker network and runs the suite.

```
script/test
```

MockServer is scaffolding kept ready for the first outbound integration: its
base URL reaches tests as `process.env.MOCKSERVER_URL`, and nothing uses it
yet. Both it and its service name are deliberately generic — leave them as they
are when branding the project.

Tests are written in `integration-test/tests/`, one file per domain/workflow,
following this shape:

```typescript
import { test } from "playwright/test";
import { expect } from "@playwright/test";

test.describe("<workflow being tested>", function() {
    test("<specific behavior>", async ({ request }) => {
        const response = await request.post("/v1/example", { data: { ... } });
        expect.soft(response.status()).toEqual(201);
        expect(await response.json()).toMatchObject({ ... });
    });
});
```

### Always assert on the full response body, not just the status code

A status code alone doesn't tell you the response shape is right — always
follow it with an assertion on the parsed body (`toMatchObject`/`toEqual`
against the fields the route actually returns).

Check the status first, but make that first check `expect.soft(...)` rather
than `expect(...)`. A soft assertion records a failure without throwing, so
if the status is wrong, the test keeps running and still prints the body
assertion's diff — telling you *why* the status was wrong (e.g. the actual
error message) instead of just that it was. A hard `expect` on the status
would abort the test right there and hide the body.

### Tests must be fully parallel-safe

Tests run concurrently and share one long-lived database — there is no
per-test or per-file reset of the database between runs. Because of that,
every test must be written so it cannot collide with any other test running
at the same time, in this run or the next:

- **Create resources through real API endpoints**, not by inserting directly
  into the database. Direct DB access (`integration-test/db/client.ts`) is for
  read-only assertions on side effects the API doesn't expose, never for
  seeding test state.
- **Use UUIDs to make unique fields unique.** Any field with a uniqueness
  constraint (email, name, slug, etc.) must be suffixed/filled with a
  generated UUID (see `uniqueSuffix()` in `integration-test/utils.ts`) so two
  tests never fight over the same value.
- **Extract IDs from API responses** and use that ID for the rest of the
  test, instead of assuming a fixed/known ID. Never hardcode an ID that
  another concurrent test run could also produce or depend on.

`auth.ts` is the one deliberate exception: it runs serially in a single worker
and the `rest` Playwright project depends on the `auth` project, so later files
can reuse the account its flow test creates.

## Conventions

- Table names are **singular** (e.g. `account`, not `users`). Note: `user` is
  effectively a reserved word in Postgres — unquoted `SELECT * FROM user`
  silently returns the session's current user, not your table. Use `account`
  for the person/login entity instead.

## Git

Never commit automatically unless specifically asked. The user reviews diffs in
LazyGit before committing themselves.
