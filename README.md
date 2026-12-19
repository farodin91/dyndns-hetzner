# dyndns-hetzner

Makes Hetzner your dyndns provider: a small Go CLI that keeps Hetzner
DNS A records pointed at your host's current public IPv4 address.
Runs as a single binary or a multiarch Docker image.

## Features

- Discovers the host's public IPv4 address automatically
- Creates missing DNS records and updates stale ones
- Replaces the full record set when an RRSet deviates (e.g. extra
  round-robin entries)
- Updates the TTL of existing records when the configured TTL changes
- Dry run mode to preview changes without calling the mutating API
  endpoints

Only IPv4 (A records) is supported; IPv6 is rejected.

## Configuration

### Environment variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `HETZNER_DNS_API_TOKEN` | yes | — | Hetzner Cloud API token with DNS read/write access |
| `HETZNER_DNS_CONFIG_PATH` | no | `./config.yaml` | Path to the config file |
| `HETZNER_DNS_DRY_RUN` | no | `false` | Set to `true` to log planned changes without applying them |

### config.yaml

```yaml
# Hetzner DNS zone to manage (required).
zone: "example.com"

# DNS TTL in seconds for new and updated records (optional, default: 180).
ttl: 180

# Record names to update with the host's public IPv4 address.
# Use "@" for the zone apex, or subdomain labels like "www" or "home".
records:
  - "@"
  - "www"
```

## Usage

### Binary

```sh
HETZNER_DNS_API_TOKEN=your-token ./dyndns-hetzner
```

Preview what would change without applying anything:

```sh
HETZNER_DNS_DRY_RUN=true HETZNER_DNS_API_TOKEN=your-token ./dyndns-hetzner
```

### Docker

Images are published to `ghcr.io/farodin91/dyndns-hetzner` for
`linux/amd64` and `linux/arm64`.

```sh
docker run --rm \
  -e HETZNER_DNS_API_TOKEN=your-token \
  -v "$PWD/config.yaml:/config.yaml:ro" \
  ghcr.io/farodin91/dyndns-hetzner
```

Add `-e HETZNER_DNS_DRY_RUN=true` for a dry run.

## How it works

1. Reads the config file and validates the zone.
2. Discovers the host's public IPv4 address.
3. Looks up the DNS zone via the Hetzner Cloud API.
4. For each configured record, fetches the RRSet and compares the
   current IP and TTL against the desired values, then creates,
   updates, or skips as needed.

## Development

```sh
go build ./...       # build
go test ./...        # run tests
golangci-lint run    # lint
golangci-lint fmt    # format (gofumpt + goimports)
```

CI runs the build, tests, and lint via GitHub Actions, and publishes
multiarch Docker images on pushes to `main` and tags.

See `AGENTS.md` for contribution conventions.

## License

MIT — see `LICENSE`.
