# Dev Tools design plan

## Purpose and constraints

Dev Tools solves repeated personal development chores without pasting sensitive
data into unrelated websites. Each signed-in person uses the tools independently;
there are no shared workspaces, public inputs or interactions between users.

- Keep server resource use low: browser computation and a small Go service.
- Keep file management, saved documents and note workflows in Files and Notes.
- Keep pasted inputs and results temporary. Persist only harmless UI preferences.
- Support the shared Razzie Cloud identity, branding, themes and mobile layout.
- Prefer platform APIs and maintained libraries to custom parsers or cryptography.

This document records the original design and its expanded utility inventory.
The [expansion](expansion.md) describes the 25-tool layout. The app follows the
contracts below; see [verification](verification.md) for completed checks and
remaining live acceptance. Static mockups remain under `docs/mockups/`.

## Utility inventory

The original nine-tool release has been expanded to the full inventory below
and six additional tools. The expansion keeps the same privacy and navigation
contracts.

| Area | Utilities | Delivery |
| --- | --- | --- |
| JSON | Format/minify, validation with error locations | Available |
| JSON | JSON Pointer lookup and structural document comparison | Available |
| Tokens | JWT and PASETO inspection, readable claims and dates | Available |
| Time | Unix seconds/milliseconds and ISO dates; UTC/local conversion | Available |
| Encoding | Base64/Base64URL, URL component encoding and decoding | Available |
| Encoding | HTML entities and hex/UTF-8 conversion | Available |
| URLs | Parse/edit scheme, host, port, path, repeated query parameters and fragment | Available |
| Identifiers | Generate UUID v4/v7; inspect version, variant and applicable timestamps | Available |
| Text | Two-input line diff | Available |
| Text | Sorting/deduplication, case conversion, character/byte/line counts | Available |
| Hashes and random data | SHA-256/384/512, HMAC generation/verification, secure random strings | Available |
| Networking | DNS queries for A, AAAA, CNAME, MX, TXT, NS, SOA, PTR and CAA | Available |
| Networking | IPv4/IPv6 inspection, CIDR membership, ranges and subnet splitting | Available |
| Regex | JavaScript matching, capture groups, flags and replacement preview | Available |
| Cron | Explain expressions and preview executions in a selected time zone | Available |
| Structured data | YAML/JSON and CSV/JSON conversion with explicit limitations | Available |
| Numbers | Binary/octal/decimal/hex conversion, bit inspection, byte-size conversion | Available |
| Certificates | Pasted PEM inspection: subject, issuer, dates, SANs and fingerprints | Available |
| Passwords | Password/passphrase generation with length and character controls | Available |
| HTTP reference | Status-code search, pasted-header inspection, cache directive explanations | Available |
| SQL | Format queries with an explicit dialect, without execution | Available |
| Unicode | Code points, UTF-8 bytes, invisible characters and normalization | Available |
| QR | Local text/URL QR generation with SVG/PNG downloads | Available |
| Colors | Color conversion, alpha previews and foreground/background contrast | Available |
| Permissions | Unix permission bits, octal and symbolic forms | Available |
| XML | Bounded formatting, validation, namespaces and XPath inspection | Available |

## Interaction design

The home view offers search, categories and favorites. Each tool has a stable
direct URL under `/tools/<slug>`. Cards open across their whole surface and have
a gold outline on hover and keyboard focus; nested favorite buttons keep their
own action. No slogans or decorative copy.

Tool views provide labeled input/output areas, explicit modes, concise errors,
copy controls and a clear action. Format and decode automatically only for small
inputs; debounce changes and cancel obsolete work. DNS always requires an
explicit Lookup action. Use stacked panels on narrow screens and side-by-side
panels when space permits. Announce errors and copy status accessibly.

JWT and PASETO appear beside each other in the token tool. Sending a decoded
field to another tool, such as a timestamp converter, is an explicit action that
moves data directly to the destination's active input. Discard the transfer after
use; do not retain a shared input cache. Do not create a general recipe engine.

Use the shared embedded PicoCSS/HTMX shell and local JavaScript modules. HTMX
changes the tool panel and its navigation state while preserving direct links
and back/forward navigation. Disable HTMX history snapshots. Keep inputs and
results only while needed by the active tool; do not retain per-tool drafts or
input history. Provide Clear for the active tool. Clearing or leaving a tool
discards its inputs/results and cancels pending work so late results cannot
restore them. Returning to a tool, including through back/forward navigation,
starts empty unless receiving an explicit transfer. A reload also starts empty.

## JSON formatting contract

- Formatting and minification change only insignificant whitespace. Preserve
  number spelling and precision, string contents, member order and duplicate
  member names. Do not round numbers through JavaScript `Number` values.
- Preserve duplicate members and show a warning; never silently keep only the
  first or last value. Compare decoded member names within each object when
  detecting duplicates.
- Select a maintained formatter that preserves these properties. A plain
  `JSON.parse`/`JSON.stringify` round trip does not meet this contract.

## Token inspection contract

### JWT

- First-release support is compact signed JWT/JWS inspection. Decode the header
  and payload with strict Base64URL and UTF-8 handling; show malformed data as an
  error rather than silently repairing it.
- Display `alg`, `kid`, common claims and NumericDate fields with explicit units
  and time zones. Separate observed expiry from authenticity.
- Display an enduring **Unverified** status. Reading claims does not establish
  signature validity, issuer trust or application authorization.
- Recognize unsupported compact JWE input and explain that its claims are
  encrypted. Do not attempt to decode ciphertext as JSON.
- Do not fetch `jku`, `x5u` or other URLs found inside tokens.

### PASETO

- Detect the `v1`–`v4` version and `local`/`public` purpose. First-release payload
  inspection supports `v4.public`, matching Razzie Cloud's gateway assertions.
  Other recognized versions show the envelope and an explicit unsupported-payload
  message until version-specific parsers and official fixtures are implemented.
- For `v4.public`, decode the body and separate its fixed-size signature before
  rendering the message. Validate the minimum body length and token structure.
  The message need not be JSON: show valid text or bytes accurately.
- For `local`, show envelope metadata and the optional footer. The encrypted
  payload cannot be inspected without decryption; never present it as claims.
- Footers are optional, readable bytes, not necessarily JSON. Display safely as
  JSON, text or hex as appropriate. They remain untrusted during inspection.
- Use **Unverified** for public messages and footers; explain that local content
  is encrypted. Never label an inspected token valid or authenticated.
- Verification, local decryption, signing and token generation are outside the
  first release. If added, use a maintained browser-compatible library with
  official test vectors; keep supplied keys in memory and handle implicit
  assertions explicitly. Do not implement cryptographic primitives ourselves.

## DNS lookup contract

DNS is the deliberate exception to browser-only processing: the requested name
and record type leave the browser. Label this next to the Lookup control and
show the resolver used. Other tool inputs must never accompany the request.

- Add authenticated `POST /api/dns` accepting only a name and allowlisted record
  type. Enforce JSON content type, same-origin mutation checks and a 4 KiB body
  limit. A POST keeps names out of ordinary request URLs and access logs.
- Use one operator-configured recursive DNS resolver through DNS-over-HTTPS.
  Default to Cloudflare's documented JSON endpoint; show the actual provider.
  Use the documented JSON adapter rather than claiming it is the standard DNS
  wire format. Do not support arbitrary user-provided resolver URLs.
- Validate names using a maintained IDNA implementation and DNS length rules;
  permit underscore labels used by TXT/service records. Accept absolute names
  with a trailing dot. Convert literal IPv4/IPv6 inputs to reverse names for PTR.
  Do not accept URLs as names or issue ANY queries.
- Set a five-second end-to-end deadline, cap upstream bodies at 64 KiB, reject
  redirects and cap the number of displayed records at 100. Report truncation.
  Bound concurrent outbound work to eight requests per replica; reject excess
  work immediately with a retryable error. No background polling or task queue.
- Return DNS status, answer/authority records, TTLs and resolver-reported flags.
  Distinguish NXDOMAIN, NOERROR with no matching data, SERVFAIL and transport
  errors. A provider-reported AD flag is not independent DNSSEC verification.
- Escape all returned record data. Do not fetch returned hosts, URLs or addresses.
  No port scanning, zone transfers or recursive website inspection.
- Queries use the configured resolver's view of DNS, not the user's LAN resolver;
  split-horizon/private names may resolve differently or fail.
- Return `Cache-Control: no-store`; do not persist query history or log names,
  answers or upstream query URLs. The external resolver still receives queries
  and may retain them under its own policy.

## Privacy and resource limits

All nondns transformations execute locally. No analytics, external scripts, CDNs,
remote fonts, service worker input caches or server-side transformation fallback.
Inputs, keys, results and query names never enter URLs, local/session storage,
error telemetry, templates or HTMX submissions. Render untrusted output as text.

Favorites and theme may use browser storage scoped by verified Gateway UUID;
they do not synchronize across browsers in the first release. Do not store raw
tokens or identity assertions there. Personal HTML and API responses are no-store.

Start with a 1 MiB UTF-8 limit per editor and a 4 MiB output cap. Restrict diff to
256 KiB and 5,000 lines per side. Use a worker with cancellation for expensive
diffs and later regex evaluation, terminating jobs after two seconds. Report a
limit error instead of freezing the UI or silently truncating output. Revisit
these initial budgets only with measured browser evidence.

Use Web Crypto for hashes/HMAC and `crypto.getRandomValues` for randomness.
Avoid modulo bias when mapping random bytes to an alphabet. Use integer-safe
date/number handling and explicit units; never guess seconds versus milliseconds.
Expose copy failures and never read the clipboard without a user action.

## Service architecture

- Independent Go module intended as `github.com/razzie-cloud/devtools`. Use the
  current platform Go toolchain when implementation begins (Planner currently
  declares Go 1.27.4). The implementation uses an independent Go module.
- Small embedded Go HTTP service: configuration, templates/assets, Gateway
  identity verification and the DNS adapter. No database, broker token, Redis,
  S3 connection, background jobs or additional worker service.
- Use `SERVICE_PORT` (8080), `ORIGIN`, `LANDING_ORIGIN`, `ACCESS_GATEWAY_URL` and
  `LOG_LEVEL` conventions, with a validated operator-only `DNS_DOH_URL`.
- Caddy forward-auth gates app routes. The app independently verifies the signed
  Gateway assertion using the existing Files/Notes verifier and synchronized
  fixtures: issuer, audience, times, method/URI and matching UUID/name. Gateway
  owns sign-in, session revocation and account management.
- Follow established public embedded GET/HEAD asset routing and private health
  probes; every tool page and DNS API request requires verified identity.
- Keep bounded key discovery/refresh, fail-closed key expiry, request/server
  timeouts, graceful shutdown and structured logs without input data.
- `/healthz` reports process liveness. Cached `/readyz` checks required identity
  key availability; DNS resolver failure is a tool error, not app-wide failure.
- Embed shared logo/favicon, local PicoCSS/HTMX and identical account-header
  assets. Include the gateway-linked username and signed admin badge, and the
  distinct cloud-home/service links. Use the existing localization conventions.
- CSP restricts browser connections to the app and forbids inline script/eval;
  permit only local workers where needed. DNS egress happens on the server.

Borrow the small embedded-service shape from Landing and the authenticated
shell/identity contract from Files, Notes and Planner. Keep token utility parsing
separate from the trusted Gateway verifier: utility input never authenticates
the user or changes server authorization.

## Existing solutions and dependency choices

Research before implementing each nontrivial parser; pin only dependencies that
are actually selected, vendor browser assets with licenses and keep builds
reproducible. The selected, pinned browser dependencies are recorded in
`internal/web/static/vendor/manifest.json`.

- [CyberChef](https://github.com/gchq/CyberChef) demonstrates established
  client-side transformations. Evaluate individual maintained libraries rather
  than embedding its full application or recipe system for this small scope.
- [Web Crypto](https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto)
  covers the selected hashes, HMAC and browser cryptographic primitives.
- [jose](https://github.com/panva/jose) is a candidate if JWT verification is
  later added; first-release inspection does not justify adding it solely to
  decode JSON segments.
- [PASETO v4 specification](https://github.com/paseto-standard/paseto-spec/blob/master/docs/01-Protocol-Versions/Version4.md)
  and official test vectors define the envelope and public-message layout.
- [Cloudflare DNS JSON API](https://developers.cloudflare.com/1.1.1.1/encryption/dns-over-https/make-api-requests/dns-json/)
  defines the initial DNS adapter. Keep tests independent of the live provider.
- For UUID v7, diffing and later cron/YAML/CSV/CIDR tools, assess maintained
  libraries and their browser footprint before selecting an implementation.
  Define cron dialect/DST behavior and conversion-loss rules before those tools
  ship; do not assume all cron or YAML implementations agree.

## Delivery and acceptance

1. Implement the protected shell and the inventory above, including the
   expanded tools described in [expansion](expansion.md). Preserve PASETO
   inspection, DNS limits and browser-local processing. Static mockups remain separate from the implemented app.
2. Verify malformed encodings, Unicode, timestamp bounds, UUID vectors, known
   hash/HMAC results, diff limits and untrusted text rendering. Test PASETO v4
   messages with signatures/footers, local tokens and unsupported versions; JWT
   expiry displays must never imply signature verification.
   JSON format/minify tests must preserve `9007199254740993`, precise decimals
   and exponent forms, and retain both members of `{"id":1,"id":2}` with a
   duplicate-key warning. Include escaped duplicate names and nested objects.
3. Use a disposable local resolver stub for all DNS tests: record types, PTR
   conversion, status differences, invalid input, redirects, timeouts, oversized
   responses, record caps, concurrency and absence of sensitive logs. Prove that
   the request cannot choose an upstream URL.
4. Browser-check light/dark, keyboard navigation, mobile widths, copy errors,
   worker cancellation and browser history with production CSP. Capture network
   traffic to prove nondns inputs stay in the browser, and DNS requests contain
   only name/type. Check that inputs are absent from browser storage/history.
   Verify that leaving and returning to a tool starts empty, explicit transfers
   are consumed once, and Clear/navigation prevent late work from restoring data.
5. Test identity spoofing/revocation, missing/expired keys and DNS origin checks.
   Run Go build/vet/full/race checks, focused browser tests and the image build.
6. Integrate in owning repositories: parent Compose/Caddy/local startup, infra
   Swarm and image selection, Landing app list/icon, release CI and contributor
   guides. Follow existing Air development and unprivileged-image conventions.
   Test `make local-up` preparation with isolated fixtures; this app adds no
   database grant or broker token. Validate stack configuration without deploying.
7. Publish component commits/images only when authorized. Use standard Git
   submodule commands for registration/pin updates. Do not publish a parent
   pointer to an unavailable component commit.

The production app and stack configuration are implemented locally. Publishing
component commits/images, updating committed parent pins and deploying remain
separate authorized actions. Browser URL editing caps query parameters at 1,000;
JSON caps nesting at 256 levels in addition to the size/time budgets above.
