# AGENTS.md

Guidance for AI coding agents working in this repository.

## Project

Source of the tochk.net website: a server-rendered Go web app backed by PostgreSQL.
Pages are rendered with [quicktemplate](https://github.com/valyala/quicktemplate).

- Go module name is `tochkru-golang` (it does not match the repo path). Local imports look like
  `tochkru-golang/internal/app/...`.
- The Go version comes from `go.mod` (`go` + `toolchain` directives). With the default
  `GOTOOLCHAIN=auto`, the `go` command downloads the right toolchain itself.

## Layout

```
cmd/tochknet/          main web server; static/ is embedded via go:embed
cmd/migrations/        golang-migrate CLI wrapper (up / down one step)
internal/app/config/   env config (envconfig, prefix TOCHKNET_)
internal/app/datastruct/  DB row structs (sqlx `db:` tags)
internal/app/repository/  SQL queries via sqlx
internal/app/service/     business logic on top of repository
internal/app/web/         HTML page handlers + in-memory page cache
internal/app/api/         internal endpoints (/ready)
internal/app/metrics/     Prometheus metrics definitions
internal/app/templates/   *.qtpl templates and generated *.qtpl.go
migrations/               NNNNNN_name.up.sql / NNNNNN_name.down.sql
```

Request flow: `web` / `api` → `service` → `repository` → PostgreSQL. Keep that layering: handlers
must not call the repository directly.

## Commands

| Task | Command |
| --- | --- |
| Regenerate templates | `make generate` (runs `go tool qtc`) |
| Build | `make build` (binary in `bin/`) |
| Build for prod (linux/arm64) | `make build-arm` |
| Run locally | `make run` (debug logs, page cache on) |
| Test | `make test` |
| Lint | `make lint` |
| Fix formatting / imports | `golangci-lint fmt` |
| Apply DB migrations | `make migrate` |

Before finishing a change, run `make generate`, `make lint` and `make test`. All three must pass.

## Configuration

Environment variables (see `internal/app/config/config.go`):

- `TOCHKNET_LISTEN_ADDR`: public HTTP listener
- `TOCHKNET_INTERNAL_LISTEN_ADDR`: internal listener serving `/metrics` and `/ready`
- `TOCHKNET_DB_URL`: PostgreSQL DSN (also used by `make migrate`)
- `TOCHKNET_CDN_BASE_URL`: prefix added to project image URLs

`.env` is git-ignored. Never commit secrets.

## Conventions

- **Templates**: edit only `*.qtpl`, then run `make generate` and commit both the `.qtpl` and the
  regenerated `.qtpl.go`. Never hand-edit `*.qtpl.go`. `qtc` is pinned in `go.mod` as a `tool`
  dependency.
- **Errors**: wrap with `github.com/pkg/errors`, using the package-qualified function name as
  context, e.g. `errors.Wrap(err, "service.GetProjectByID")`.
- **Logging**: `github.com/sirupsen/logrus`, imported as `log`.
- **Page handlers** have the signature
  `func (web *Web) XPageHandler(w http.ResponseWriter, r *http.Request) (string, error)`.
  They return rendered HTML and are registered through `web.Wrapper` in `cmd/tochknet/main.go`.
- **Page cache**: when the server runs with `-cache`, `Wrapper` caches responses by URL path for
  every route except those under `/admin/` and `/project/`. A new page whose output depends on
  anything other than the path (query string, headers) must be excluded there.
- **Migrations**: add a new numbered `up`/`down` pair. Never edit a migration that has already
  been applied.
- **Imports**: three groups (standard library, third-party, `tochkru-golang/...`).
  `golangci-lint fmt` enforces this.

## Linting

`golangci-lint` v2 with the config in `.golangci.yml`. CI pins the version in
`.github/workflows/makefile.yml`. Use the same version locally to avoid surprises. Generated
files are excluded automatically.

Fix the code rather than adding `//nolint`. If a suppression is unavoidable, name the linter and
give a reason: `//nolint:linter // why`. `nolintlint` rejects anything less.

## CI / deployment

`.github/workflows/makefile.yml` runs lint and tests, then builds a linux/arm64 binary and deploys
it to the production server over SSH, restarting the `tochknet` systemd service. Treat changes to
that workflow, to the Makefile `build-arm` target, or to the binary name as production-affecting.
