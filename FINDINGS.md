# Open Findings

Findings from the code review of `main.go`. Findings #1, #2, #3, #4, #7, #8, #9,
and #10 have been resolved. The items below remain open.

## #5 — TTL is never updated on existing records

**File:** `main.go` — `ensureRecord()` / `updateRecord()`

`ensureRecord()` receives `ttl` but `updateRecord()` does not accept or use it.
`SetRRSetRecords` only replaces record values, so a config TTL change is silently
ignored for existing records.

**Fix:** Pass `ttl` through to `updateRecord()` and include it in the update
call (the Hetzner API may require a separate TTL update endpoint).

## #6 — Potential 404 handling issue

**File:** `main.go` — `ensureRecord()`

```go
rrset, resp, err := client.Zone.GetRRSetByNameAndType(ctx, zone, rrsetName, hcloud.ZoneRRSetTypeA)
if err != nil {
    log.Fatalf("Failed to get RRSet: %v", err)
}
```

If hcloud-go returns a 404 as an error (rather than `(nil, resp, nil)`) when the
RRSet does not exist yet, the program exits instead of creating the record.

**Fix:** Verify hcloud-go's 404 behavior for `GetRRSetByNameAndType`. If 404s
come back as errors, distinguish "not found" from real failures and proceed to
`createRecord()` on 404.
