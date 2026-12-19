# AGENTS.md

## Project overview

Go CLI tool that updates Hetzner DNS A records with the host's public IPv4
address. Single-binary Docker image, configured via `config.yaml` and the
`HETZNER_DNS_API_TOKEN` / `HETZNER_DNS_CONFIG_PATH` environment variables.

## Git workflow

- Never commit or push directly to `main`. Use a feature branch and open a PR.
- Run `git commit` and `git push` as separate commands, never combined.
- Commit messages are short and informal (see history: "fix build", "update
  yaml and publicip"). Keep the Mistral Vibe co-author trailer.

## Build, test, lint

```sh
go build ./...
go test ./...
golangci-lint run
```

CI runs `go build` + `golangci-lint` (Go Build workflow) and a multiarch Docker
build (Docker publish workflow). Both must pass before merging.

## Code conventions

- Formatting: `gofumpt` + `goimports` (enforced by golangci-lint).
- Linters of note: `gocritic`, `govet`, `errcheck`, `lll` (130 chars).
- **Gotcha — `exitAfterDefer`:** `log.Fatal*` calls `os.Exit(1)`, which skips
  deferred functions. Never place `log.Fatal*` after a `defer` in the same
  function (e.g. after `defer stop()` from `signal.NotifyContext`).
- Error handling in `main()` uses `log.Fatal*`; the `loadConfig()` helper
  returns errors for testability.

## Configuration

`config.yaml` fields: `zone` (required), `ttl` (optional, default 180),
`records` (list of record names, `"@"` for zone apex).

## Known issues

See `FINDINGS.md` for open code-review findings (#1 inverted HTTP status
checks, #4 single-record comparison, #5 TTL not updated, #6 404 handling).
