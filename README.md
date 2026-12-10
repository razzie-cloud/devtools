# Dev Tools

A private Razzie Cloud developer toolbox with 25 tools. Formatting, conversion,
inspection and generation run in the browser. Only DNS lookups use the Go
service. There is no database, broker token or saved document storage.

## Run

From the Razzie Cloud parent, run `make local-up`, then open
<http://devtools.localhost:8080> and sign in through Access Gateway. `LOCAL_PORT`
changes the shared port. Local Compose uses Air with a read-only source mount;
reload the browser after compilation. The standalone app requires a Gateway
with signed PASETO identity discovery and a proxy that strips incoming identity
headers, performs forward auth and forwards the verified UUID/name/assertion.

```sh
ORIGIN=http://devtools.localhost:8080 \
LANDING_ORIGIN=http://home.localhost:8080 \
ACCESS_GATEWAY_URL=http://127.0.0.1:8081 go run ./cmd/devtools
```

This standalone command does not create authentication sessions or bypass the
proxy. Never expose the private listener directly as an unauthenticated service.

| Setting | Flag | Default / purpose |
| --- | --- | --- |
| `SERVICE_PORT` | `--port` | `8080`, private HTTP listener |
| `ORIGIN` | `--origin` | Required exact public app origin |
| `LANDING_ORIGIN` | `--landing-origin` | `https://home.razzie.cloud` |
| `ACCESS_GATEWAY_URL` | `--access-gateway-url` | Required discovery origin; private HTTP is supported |
| `DNS_DOH_URL` | `--dns-doh-url` | `https://cloudflare-dns.com/dns-query`; operator-only HTTPS JSON endpoint |
| `LOG_LEVEL` | `--log-level` | `INFO`; DEBUG/INFO/WARN/ERROR |

Parent Compose and Swarm use `DEVTOOLS_DNS_DOH_URL` for the resolver setting.
Swarm selects `DEVTOOLS_IMAGE_TAG` and runs two stateless replicas. Publishing
component commits/images and deploying remain separate authorized actions.

## Use and privacy

Tools have direct links at `/tools/<slug>`. The directory and sidebar group them
by category; search and personal favorites help find frequently used tools.

| Category | Direct tool slugs |
| --- | --- |
| Data | `json`, `json-explorer`, `convert`, `sql`, `xml`, `uuid`, `numbers` |
| Text | `diff`, `text`, `unicode`, `regex` |
| Encoding | `encoding`, `qr` |
| Time | `time`, `cron` |
| Networking | `dns`, `ip` |
| Security | `tokens`, `hashes`, `certificates`, `passwords`, `chmod` |
| Web | `urls`, `http`, `colors` |

See the [tool layout and behavior](docs/expansion.md) for the expanded inventory.
All existing tool URLs remain valid. Theme follows the system unless changed.
Only theme/favorites persist in browser storage, under the verified Gateway UUID.

Inputs/results live only in the active tool. Clear, navigation and reload discard
them, cancel workers/requests and suppress late output. Expiry-time transfer to
Time is explicit and consumed once. There is no input history, per-tool draft,
authentication-triggered cleanup or server transformation fallback. Browser
memory/clipboard erasure is not promised. Copy writes only on a user click.

JWT and PASETO inspection always stays unverified. Only v4.public messages are
inspected; local payloads remain encrypted, with readable untrusted footers.
The utility never verifies/signs/decrypts tokens or fetches URLs from claims.
JSON format/minify preserves number lexemes and duplicate members, warning on
repeated decoded names. Expensive transformations use cancellable workers. Time requires an
explicit unit or ISO timestamp with an offset; seconds support millisecond
precision. The URL editor accepts HTTP(S) URLs and follows browser URL normalization and can change query
encoding; signed URLs may become invalid. At most 1,000 query parameters are
editable. HMAC keys are UTF-8 and signatures are hex.

DNS needs an explicit Lookup. Its POST contains only name/type and uses the
configured resolver's view, which may differ from a LAN resolver. DNSSEC AD is
resolver-reported, not independently verified. Query names, answers, tokens and
keys are absent from application logs and URLs. The external resolver sees DNS
queries and may retain them under its own policy.

Default limits: 1 MiB per editor, 4 MiB output, 256 JSON nesting levels; diff permits
256 KiB/5,000 lines per side and a two-second worker budget. DNS has a 4 KiB
request limit, five-second deadline, 64 KiB upstream cap, 100 displayed records
and eight concurrent lookups per replica. Individual tools have tighter limits
listed in the [expansion reference](docs/expansion.md). Excess DNS work returns retryable 429;
there is no queue. The DNS JSON adapter is compatible with Cloudflare's documented
API; it is not the standard DNS wire format.

## Verify

```sh
go build ./...
go vet ./...
go test ./...
CHROMIUM_EXECUTABLE_PATH=/usr/bin/brave go test -race ./...
docker build -t devtools:check .
```

Tests use disposable loopback Gateway and resolver stubs; no real DNS requests
or databases. Browser tests skip unless `CHROMIUM_EXECUTABLE_PATH` is set and
are required in CI. Set `DEVTOOLS_SCREENSHOT_DIR` to capture rendered production
screens. See [verification](docs/verification.md), [design](docs/design.md) and
[static mockups](docs/mockups/README.md). Mockups retain their fixed examples;
they are separate from the implemented app.

The repository is a local parent submodule with origin
`https://github.com/razzie-cloud/devtools.git`. Its remote remains unpublished;
publish component commits before publishing the parent pin.

## Translation catalogs

Backend messages use `internal/locale/<tag>.json`. Browser messages have independent
catalogs at `internal/web/static/<tag>.json`; the browser loads the selected tag
and caches successful downloads for the page lifetime. Missing or invalid downloads
fall back to the English source text and can be retried on later navigation.

To add a language, add both catalogs with a BCP 47 filename such as `de.json`.
The backend discovers languages from filenames; the browser uses the negotiated
tag without language-specific branches. Browser and backend key sets may differ.
`static/en.json` is empty because browser calls already contain English text.
Catalog coverage, placeholder checks and browser tests cover each set separately.
