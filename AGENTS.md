# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## This Template

- Everything runs in Docker (`compose.yml`: `db` MySQL 8.4, `app` Go server via air, `queue` worker via air, `vite` dev server). Run Go commands inside the container: `docker compose exec app go test ./...`, `docker compose exec app go run . route:list`. Frontend checks: `docker compose exec vite npm run check`.
- The database is MySQL (`go.laravel.com/db/mysql`). The `app` container runs `migrate --force` on every rebuild (`docker/dev/serve.sh`, called from `docker/dev/air-web.toml`), so new migrations apply on save.
- User-facing copy (pages, validation messages, error page) is Japanese. Add `.Message("...")` in Japanese to every validation rule.
- Never read or edit `.env`; document new settings in `.env.example` (Japanese comments).
- `bootstrap/app.go` refuses to start in production with the example `APP_KEY`; keep that guard.
- `security/csp.go` sends a nonce-based `Content-Security-Policy` on every response. An inline `<script>` in `resources/views/app.html` must carry `nonce="{{cspNonce}}"`; tags written by `vite`/`viteReactRefresh` get it automatically.
- The task feature is the reference implementation: follow it for new resources (`models/task.go` scopes + `ManageTask` policy returning `auth.DenyAsNotFound()`, `handlers/tasks` CRUD, `handlers/taskcompletions` sub-resource instead of custom verbs, `actions/tasks.go` for reusable domain operations, a queued listener in `listeners/tasks.go`, a named scheduled function in `commands/schedule.go`, and the matching tests in `tests/feature/`). Design rationale lives in `docs/ARCHITECTURE.md`.
- `ActingAs` returns a new test client; reassign it (`client = client.ActingAs(&user)`) when making several requests.
- CI (`.github/workflows/ci.yml`) runs gofmt, `go vet ./...`, `go test -race ./...`, `npm run types:check`, `npm run check`, and `npm run build`; keep all of them green.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
