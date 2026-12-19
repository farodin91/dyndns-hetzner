# Findings

All findings from the code review of `main.go` have been resolved:

| # | Finding | Status |
|---|---------|--------|
| 1 | Inverted HTTP status checks in `updateRecord`/`createRecord` | Fixed — rely on `err != nil` only |
| 2 | File handle never closed | Fixed — `loadConfig` uses `defer file.Close()` |
| 3 | Garbled `log.Fatal` multi-arg output | Fixed — `loadConfig` returns wrapped errors |
| 4 | Only first RRSet record checked | Fixed — update triggers on any deviation |
| 5 | TTL never updated on existing records | Fixed — `changeTTL` via `ChangeRRSetTTL` |
| 6 | 404 on missing RRSet fataled instead of creating | Fixed — accept `http.StatusNotFound` |
| 7 | Misleading `PublicIPTTL` constant name | Fixed — renamed `PublicIPTimeout` |
| 8 | No test files | Fixed — `main_test.go` with 5 tests |
| 9 | No signal handling | Fixed — `signal.NotifyContext` |
| 10 | Empty `config.yaml` values | Fixed — example values and comments |
