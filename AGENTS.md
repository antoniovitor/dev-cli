# Repository Guidelines

## Project Structure

The `dev` CLI is a single Go `main` package at the repository root. Start with `main.go` for command routing, `environment.go` and `tools.go` for sandbox creation, and `launch.go` and `wrapper.go` for calls to `sbx`. Local domain handling spans `registry.go`, `dns.go`, and `service.go`.

Tests sit beside the source in `*_test.go`. Check `GLOSSARY.md` for project terminology and `docs/adr/` before changing port mappings, DNS, or project discovery.

## Build and Development

Use Linux, Bash, Go 1.24 or newer, and a C compiler with `CGO_ENABLED=1` for SQLite.

- `make build` compiles `bin/dev` with read-only Go module metadata.
- `./bin/dev --help` checks the local build without installing it.
- `make fmt` runs `gofmt` on all root Go files. Use `gofmt -w tools.go` to format one file.
- `go vet ./...` checks for common Go mistakes.

## Coding Style

Use tabs for Go indentation and let `gofmt` handle alignment. Follow Go naming conventions such as `parsePorts` for package helpers and `ReadInventory` for exported functions. Keep initialisms uppercase in names such as `IP` and `DNS`. Keep secrets out of `sbxenv.yaml`.

## Testing

Use Go’s `testing` package and name tests `Test<Behavior>`. Use `t.TempDir()` and `t.Setenv` to isolate filesystem and configuration changes. Run `go test -run '^TestOneOffKitLaunch$' .` for a focused check and `make test` for the full suite with race detection.

Live tests create disposable sandboxes. Verify `sbx ls` works before running `make live`. Run `make live-domains` only after `dev setup` has configured host DNS.

## Commits and Pull Requests

Recent commits use short, lowercase imperative subjects such as `update readme`. Describe the specific change, for example `add opencode to kit selection`.

In pull requests, explain the user-visible change, link relevant issues, and list checks run. For interactive CLI changes, include a short terminal transcript or screenshot showing the affected prompts.
