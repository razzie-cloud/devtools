# Dev Tools verification

Implementation checked on 9 December 2026. All checks use local, disposable
fixtures; nothing was pushed, released or deployed.

## Completed

- Go build, vet, full unit/browser suite and full race suite. Shared identity,
  logging, health and healthcheck tests accompany the borrowed implementations.
  Gateway identity fixtures are byte-identical to Planner's current wire fixture.
- Authenticated full pages and HTMX fragments; mandatory signed assertions,
  missing/spoofed identity, request binding, signed admin display, escaped names,
  public exact-file assets and private probes. Readiness fails on expired keysets
  and recovers after discovery succeeds.
- DNS tests use an HTTP stub injected into the resolver, never the live provider.
  They cover IDNA, underscore labels, trailing dots, IPv4/IPv6 PTR conversion,
  denied ANY/URL inputs, POST origin/content-type/field/body validation, redirect
  rejection, invalid/oversized upstream responses, 100-record truncation, deadlines,
  eight-request concurrency and sanitized error/log output.
- Real Brave/Chromium executes all nine tool actions. Browser assertions cover
  JSON large integers, precise decimals/exponents, decoded duplicate keys,
  malformed JSON/encoding, Unicode, timestamp bounds/offsets/fractions, UUID v4/v7
  and the RFC v7 timestamp, SHA-256/HMAC vectors, verification and random alphabets.
  Official PASETO v4 success vectors cover message/signature separation and
  readable footers, including non-JSON footers; local content stays encrypted.
  Malformed and unsupported token layouts have separate cases. These inspection
  tests do not perform cryptographic token verification.
- All ten production views render in light/dark at 320, 390, 768 and 1440 pixels
  (80 layouts). Checks include headings, page overflow, loaded assets, account
  visibility, consistent action heights, desktop pane edges, tool samples,
  filtering/favorites, gold card focus, repeated URL parameters and invalid-edit
  errors, clipboard denial, diff limits and the Hungarian shell.
  Sixteen production screenshots cover directory/JSON/tokens/DNS at 390/1440.
  Representative desktop/mobile screenshots were visually inspected.
- HTMX navigation preserves the header; direct links, Back/Forward, Clear,
  one-time expiry transfer and worker cancellation pass. Returning to a tool
  starts empty. Browser capture permits only local GETs and DNS POSTs containing
  exactly name/type. Input sentinels are absent from URLs and browser storage.
- Parent Compose validates with example settings in normal and tokenless modes,
  including the storage-demo profile. `make local-up`'s isolated fixture covers
  missing Dev Tools/Planner submodules and preserves existing credentials.
- Offline image-tag selection tests, shell syntax and complete infrastructure
  helper suite, including Dev Tools replica readiness without broker credentials.
  Swarm `make config` validates with placeholder image tags and the example env;
  it does not select or contact production images. Landing build/vet/race passes
  with the new app entry and local icon.
- The existing counted Caddy regression includes `devtools.localhost` and passes
  public/admin access, cache expiry, reload, restart and disabled-cache cases
  against the local custom binary with disposable loopback upstreams. This checks
  proxy routing/cache policy, not a live passkey/SSO flow.
- Production Docker image builds on the verified local Linux Docker daemon,
  with embedded local assets/licenses and UID/GID 10001. The Air development
  image also builds. There is no JavaScript build step or runtime external asset.

## Limits and release handoff

Full-stack browser sign-in, callback, gateway-session revocation and public
DNS/TLS acceptance have not been run against the deployed platform. The app
checks signed assertions independently; Gateway owns live revocation. Live DNS
provider behavior was deliberately excluded from tests. Browser memory erasure,
clipboard history and operating-system retention are not promised.

Publish component commits and a tagged GHCR image before publishing parent pins or
selecting `DEVTOOLS_IMAGE_TAG`. Deploying the changed Swarm stack requires the
new hostname and `landing_apps_v8` config. No deployment is implied here.

Screenshots are in [light](screenshots/light/) and [dark](screenshots/dark/).
The [mockup guide](mockups/README.md) describes the earlier fixed examples.

Run browser checks with `CHROMIUM_EXECUTABLE_PATH=/usr/bin/brave go test -race ./...`.
Set `DEVTOOLS_SCREENSHOT_DIR` to regenerate the sixteen production screenshots.
Official vectors in `tests/testdata/paseto-v4.json` come from
<https://github.com/paseto-standard/test-vectors/blob/master/v4.json> and include
public test-only keys; no production credentials are used.
