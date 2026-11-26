# Fantasy Draft Assistant

Backend for a fantasy football draft assistant: integrates with Yahoo/Sleeper/ESPN
to monitor live drafts, uses AI to recommend picks, and serves a server-rendered
(HTMX) web frontend plus a CRUD API.

## Stack

- **Language:** Go
- **HTTP framework:** [Gin](https://github.com/gin-gonic/gin) for JSON API routes. For
  HTMX HTML responses, bypass Gin's `LoadHTMLGlob`/`c.HTML()` — it
  parses all templates into one global namespace, which collides on
  repeated block names (e.g. `{{define "content"}}` in every page). Build
  `html/template.Template` sets yourself and render straight to `c.Writer`
  (an `http.ResponseWriter`) instead.
- **Frontend:** server-rendered HTML via HTMX (no React/Svelte/Angular)
- **Database:** PostgreSQL, migrations via golang-migrate
- **Local runtime:** Docker Compose

## Layout

- `cmd/api` — CRUD API + web frontend binary
- `cmd/draft-agent` — AI draft-recommendation binary
- `internal/` — shared packages (auth, config, draft, platform, ai, store), not importable outside this module
- `internal/platform/{yahoo,sleeper,espn}` — one package per fantasy platform integration
- `web/templates`, `web/static` — server-rendered templates and static assets, served by `cmd/api`
- `db/migrations` — golang-migrate SQL migrations, numbered sequentially (`NNNNNN_description.up.sql` / `.down.sql`)
- `integration-test` — Playwright integration tests, run against the dockerized stack via `script/test`

This is a single monorepo/module. The API and the AI agent are separate binaries
(independently deployable) but share `internal/` packages — don't split into
separate repos.

## Running locally

```
script/server        # tears down existing containers, builds, runs full stack (postgres + migrate + api + draft-agent)
script/build         # build images only, no cache
```

Every `script/server` run starts from a fresh database — Postgres has no
persistent volume, and migrations re-run from scratch each time. Don't add a
volume back without discussing it; that behavior is intentional.

Copy `.env.example` to `.env` to configure locally.

## Integration tests

Integration tests live in `integration-test/` and run in a dockerized
Playwright environment against the real stack, not against mocks of our own
code. `script/test` stands up `compose.yml` (postgres, migrate, api,
draft-agent), waits for `api` to report healthy, then stands up
`compose.test.yml` (a MockServer instance for stubbing the Yahoo/Sleeper/ESPN
platform APIs, plus the Playwright runner) on the same Docker network and
runs the suite.

```
script/test
```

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

## Conventions

- Table names are **singular** (e.g. `account`, not `users`). Note: `user` is
  effectively a reserved word in Postgres — unquoted `SELECT * FROM user`
  silently returns the session's current user, not your table. Use `account`
  for the person/login entity instead.

## Git

Never commit automatically unless specifically asked. The user reviews diffs in LazyGit before committing themselves.
