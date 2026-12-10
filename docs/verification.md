# Dev Tools verification

Original implementation checked on 9 December 2026; the 25-tool expansion was
checked on 10 December 2026. All checks use local, disposable fixtures; nothing
was pushed, released or deployed.

## Sidebar and footer (10 December 2026)

- The sidebar divider spans the complete page. On tablet/desktop, its contents
  stay below the sticky header and fill the available viewport, with Theme at
  the bottom and an independently scrolling tool directory. Mobile keeps its
  compact navigation. The existing English/Hungarian input-retention note now
  appears on the right of the workspace footer.
- Build, vet, parent `make test-localization`, the full race/browser suite
  (94 checks across ten packages), and the local production image build pass.
  Browser regressions check the full-height divider, bottom alignment, footer
  alignment and stationary sidebar/theme control while scrolling, with collapsed
  and expanded categories. Existing navigation/history and input-discard checks
  still pass.
- Production screenshots were refreshed. English/Hungarian layouts were checked
  in both themes at 320/390/768/1440/1920 pixels, including expanded navigation
  at 600-pixel viewport height and theme changes after scrolling. Representative
  desktop/tablet/mobile screenshots were visually inspected. All fixtures were
  local; live SSO/provider acceptance and deployment were not run.

## Expansion checks (10 December 2026)

- Seventeen per-tool implementation assignments completed: sixteen additional
  tool pages and the expanded Encoding page. The directory now contains 25
  tools in seven categories. Gzip and semantic version tools remain excluded.
- `go build ./...` and `go vet ./...` pass. The complete
  `CHROMIUM_EXECUTABLE_PATH=/usr/bin/brave go test -race ./... -count=1`
  suite passes: 86 tests across ten packages, including all tool browser tests.
- The production browser matrix passes for all 26 views in light/dark at
  320/390/768/1440 pixels (208 layouts), plus permission-checkbox mode at all
  eight combinations. Checks cover overflow before/after results, adjacent
  control heights, panel heading/edge alignment, shared checkbox edges,
  account visibility, category navigation and card focus.
- The screenshot run captured 228 frames including initial system-theme views
  and collapsed/expanded category navigation.
  Representative desktop, tablet and mobile contact sheets were visually
  inspected. Thirty-two representative images are retained in screenshots/,
  including the directory, expanded desktop/tablet sidebar, QR codes, colors
  and permission controls.
- Every added tool works through the production worker/lifecycle and direct
  links. Tests cover known vectors, malformed inputs, precision boundaries,
  resource limits, mode switches, actual actions and Clear. Regex additionally
  tests catastrophic-pattern timeout, output amplification preflight and
  cancellation on navigation. XML and colors use bounded native DOM APIs.
- Sidebar categories use native details/summary controls and start collapsed.
  Enter and Space toggle them, categories expand independently, and choices
  survive HTMX navigation and Back/Forward without entering browser storage.
  Reload resets them. Closing the active category leaves its draft unchanged;
  the current category stays marked. Both states pass shared-edge/target-size
  checks at tablet/desktop widths; the compact mobile navigation is preserved.
- HTMX navigation across all added tools retains the shared header and fresh
  inputs/results. History, one-time transfers, late-result suppression,
  clipboard failure and valid empty output remain covered. Network capture
  permits only same-origin asset/page GETs and DNS name/type POSTs; pasted
  sentinels do not enter storage or URLs. The production CSP passes.
- Server/browser Hungarian catalogs are identical, with source copy for the
  complete tool inventory. Shared account CSS and logo remain byte-identical
  to Planner. Browser dependencies have pinned integrity, provenance and
  retained licenses; 533 relative JS imports resolve to local files.
- The production Docker image builds as `devtools:check` on the verified local
  Unix-socket daemon. No database, broker grant, new server API, frontend build
  pipeline or runtime external assets were added.

## Original release checks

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

## Catalog discovery — 10 December 2026

- Server and browser copy now share one embedded catalog; no separately fetched
  Hungarian dictionary can fail or drift. Each HTMX swap refreshes browser messages.
  Cron/color generated labels use that catalog instead of language branches.
- BCP 47 catalog filenames register languages automatically. Ordinary Go tests
  cover regional/weighted negotiation, fallback, catalog validity, coverage and
  third-language discovery. Parent checks also reject missing template copy,
  duplicate keys and placeholder mismatches.
- Final build/vet, the full race/browser suite (94 checks across ten packages),
  and the local production image build passed. Cron/color tests use the actual
  Hungarian catalog. Fixtures were local; nothing was published or deployed.

## Separate browser/backend catalogs — 10 December 2026

- Partially reversed `3365cd8`: browser JSON is served separately again at
  `/static/<tag>.json`, and full backend dictionaries are no longer embedded in
  HTML. Backend filename discovery, weighted/regional matching, English fallback,
  missing accessible-label translations and catalog validity/coverage remain.
- Browser loading uses the selected tag for every language, with an empty English
  catalog, successful-download caching, source-text fallback on network/HTTP/JSON
  failures and retries on later navigation. HTMX initialization ignores stale
  async loads. Cron/color labels use the browser catalog without language branches.
- Each catalog set has its own key coverage. Paired-language checks prevent adding
  a backend language without a browser file; parent checks validate placeholders
  and duplicate keys in both sets. No shared repository dependency was added.
- Build, vet, the full race/browser suite (95 checks across ten packages) and a
  local image build passed. Browser checks cover an arbitrary third-language tag,
  invalid/missing downloads, recovery, cached loads and a language change after
  an app swap. The existing layout matrix and later full-height sidebar checks
  passed; representative light/dark screenshots were visually inspected in /tmp.
- The later sidebar commit is preserved. No production service, live resolver,
  publication or deployment was used.
