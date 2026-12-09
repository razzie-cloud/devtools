# Dev Tools mockups

These are static, interactive design previews. There is no Go service, Gateway
connection, DNS resolver connection or production transformation engine.

## Preview

From the Razzie Cloud parent, run `go run scripts/serve.go` and open
<http://127.0.0.1:8765/devtools/docs/mockups/index.html>.
Alternatively, from this repository, run
`python3 -m http.server 8765 --bind 127.0.0.1` and open
<http://127.0.0.1:8765/docs/mockups/index.html>. Use HTTP, not `file://`, so HTMX
can fetch the local fragments. Stop the preview server when finished.

## Screens

| Screen | Light | Dark | Examples |
| --- | --- | --- | --- |
| Tool directory | [Open](index.html) | [Open](dark/index.html) | Search, categories, favorites, full-card links |
| JSON | [Open](json.html) | [Open](dark/json.html) | Format, minify, validation, duplicate keys, error |
| Tokens | [Open](tokens.html) | [Open](dark/tokens.html) | JWT, PASETO public/local, unsupported version, malformed input |
| Time | [Open](time.html) | [Open](dark/time.html) | Seconds, milliseconds, ISO, UTC/Budapest |
| Encoding | [Open](encoding.html) | [Open](dark/encoding.html) | Base64 example and malformed-input state |
| URLs | [Open](urls.html) | [Open](dark/urls.html) | Editable component fields and repeated parameters |
| UUIDs | [Open](uuid.html) | [Open](dark/uuid.html) | Fixed v7 generation and inspection |
| Diff | [Open](diff.html) | [Open](dark/diff.html) | Line changes and input-limit state |
| Hashes | [Open](hashes.html) | [Open](dark/hashes.html) | Fixed SHA-256 vector |
| DNS | [Open](dns.html) | [Open](dark/dns.html) | Answer, no data, NXDOMAIN, timeout |

## Interaction limits

- Load sample fills the active editor. Actions load fixed, authored fragments,
  irrespective of entered values. Mode/indentation selectors show planned
  controls; they do not change the fixed result. Other-state buttons demonstrate
  specific outcomes without interpreting input. No custom parsers or crypto are
  implemented in these mockups.
- DNS Lookup uses a local documentation fixture. It never submits the name or
  calls Cloudflare. The server-lookup label describes the planned application.
- Inputs have no submitted names, HTMX uses `hx-params="none"`, and every fixture
  request is a local GET. No entered values go into requests or browser storage.
- Clear discards active input/output and cancels pending example requests. Leaving
  the tool clears its fields; returning with browser history starts empty.
  There are no per-tool drafts, shared input caches or authentication cleanup.
  Explicit transfers are described in the design but are not demonstrated here.
- Favorites work only within the current directory page and reset on leaving it.
  Theme links return to the same screen with empty inputs. Account and cloud-home
  links use `example.invalid` placeholders. The sample account is an administrator.
- Copy output uses the browser clipboard on a user click; denied access produces
  a visible error. The preview never reads the clipboard.

## Verification

Brave/Chromium passed all ten screens in both themes at 320, 390, 768 and
1440 pixels (80 layouts). Checks covered page overflow, loaded assets, visible
account controls, header centerlines, equal action heights and desktop pane
alignment. Search, category/empty filters, independent favorites, sample loading,
all state fixtures, Clear, back/forward navigation and same-screen theme links
passed. Clipboard denial shows a visible error; a delayed fixture response cannot
restore output after Clear. Captured requests were local GETs with no input
values, query strings, failed responses or browser/CSP errors.

Sixteen full-page screenshots cover the directory, JSON, tokens and DNS in both
themes at 390 and 1440 pixels. Representative screenshots were visually inspected.
Start with [light JSON](json-desktop.png), [dark directory](dark/index-desktop.png)
and [dark mobile DNS](dark/dns-mobile.png). All page asset/fragment links resolve;
seven shared asset/license copies match the existing Notes preview byte-for-byte.

Static previews do not establish production acceptance for authentication, DNS,
cryptography, parsing, workers or browser memory erasure. No production Go/image
build was needed, and nothing was deployed or pushed.

All runtime assets are local, with exact PicoCSS, HTMX, account-header and brand
copies. Third-party licenses are in `assets/`. There is no frontend build step.
