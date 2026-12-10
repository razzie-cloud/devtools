# Dev Tools expansion

The directory contains 25 tool pages, grouped in this order:

| Category | Tools |
| --- | --- |
| Data | JSON formatter, JSON explorer (Pointer and structural comparison), YAML/CSV converter, SQL formatter, XML inspector, UUID generator, Number converter |
| Text | Text diff, Text utilities, Unicode inspector, Regex tester |
| Encoding | Encoding (including HTML entities and hex/UTF-8), QR code generator |
| Time | Time converter, Cron explorer |
| Networking | DNS lookup, IP/CIDR calculator |
| Security | Token inspector, Hashes & random data, Certificate inspector, Password generator, Unix permissions |
| Web | URL editor, HTTP reference, Color & contrast |

Search, category filtering and favorites remain at the top of the directory.
The desktop sidebar groups tools in native disclosures, collapsed on a fresh
load. Each category expands independently; choices survive HTMX navigation and
history within the current page and reset on reload. Collapsing a category does
not discard the active tool input. The active category stays marked when closed. Mobile retains All tools and Favorites plus the theme control. Each tool
keeps the existing options toolbar, equal-height panel headings, input/output
panels, explicit actions, accessible feedback and gold focus treatment. Directory
counts derive from the registry. Existing direct URLs remain valid.

All processing except DNS stays local. No saved inputs, network lookups, inline
scripts, eval, frontend build pipeline, new server APIs or persistence. Workers
run expensive transformations with the existing two-second deadline. Clear and
navigation cancel work and discard results. English/Hungarian copy stays in sync.
Gzip/deflate and semantic version tools are explicitly excluded.

## Tool behavior and limits

| Tool | Behavior |
| --- | --- |
| JSON explorer | RFC 6901 lookup retains source spelling. Comparison ignores object order, preserves array order and compares numeric spelling exactly. Duplicate-key ambiguity is rejected. 256 KiB/document, 128 levels, 200 differences. |
| YAML/CSV converter | YAML 1.2 only; aliases, tags, duplicate keys and precision-changing numbers are rejected. CSV uses string cells and flat consistent rows; type/null loss is explicit. 64 levels, 10,000 rows, 1,000 columns. |
| SQL formatter | PostgreSQL, MySQL, SQLite, SQL Server and standard SQL. Preserves case/literals; formatting does not execute or validate SQL. 256 KiB. |
| XML inspector | Native detached XML parsing, no DTD. Mixed content is preserved; serialization normalization is explicit. 64 KiB, 2,000 nodes/attributes, depth 64; bounded XPath subset with 200 results. |
| Number converter | BigInt integer bases, 8–256-bit raw/signed patterns and exact SI/IEC byte conversion. 4 KiB; byte amounts have tighter decimal limits. |
| Text utilities | Stable sorting/deduplication, six case conversions and explicit unit/point/byte/line counts. Line operations retain uniform separators and reject mixed endings. 256 KiB, 20,000 lines. Native textareas may normalize pasted line endings. |
| Unicode inspector | Code points, offsets, UTF-8 bytes, invisible/control categories, graphemes and four normalization forms. Rejects lone surrogates. 64 KiB, 512 detailed points with full counts. |
| Regex tester | JavaScript dialect, capture groups/flags and native replacement syntax. Worker-only evaluation, preflight allocation limits, two-second deadline. 256 KiB subject, 4 KiB pattern/replacement, 1,000 matches, 64 captures. |
| Encoding | Existing Base64/URL modes plus full HTML text-reference rules and strict hex/UTF-8 conversion. No HTML rendering; BOM is preserved in hex decoding. |
| QR generator | UTF-8 text, L/M/Q/H correction, 256/512/1024 px and local SVG/PNG downloads. 2 KiB plus correction-dependent QR capacity; scanner UTF-8 support varies. |
| Cron explorer | Explicit five-field Vixie-style syntax, IANA zones and day-field OR. Ten runs within ten years; no scheduling. Fixed clock times run once in a repeated hour and at the first valid instant after a gap; interval schedules repeat folded hours and skip missing times. |
| IP/CIDR calculator | Strict IPv4/IPv6 parsing, exact ranges/counts, membership and at most 256 complete subnets. IPv4 /31 and /32 behavior is explicit; IPv6 has no broadcast. 256-byte network input. |
| Certificate inspector | PEM subjects/issuers, SANs, dates, algorithms and SHA-256 fingerprints. No trust, revocation or hostname verification. 10 certificates, 64 KiB each, 256 KiB bundle. |
| Password generator | Unbiased Web Crypto sampling, selected character groups, 8–128 characters or 4–12 EFF words, batches up to 20. Entropy describes generation only; no group-presence guarantee. |
| Unix permissions | Octal, nine-character symbolic form and twelve grouped checkboxes; setuid/setgid/sticky explanations. No shell expressions or filesystem changes. 32-byte text input. |
| HTTP reference | IANA status snapshot (2026-12-08), ordered/repeated headers and context-aware cache explanations. No requests; no overall cacheability decision. 64 KiB, 200 fields, 8 KiB/line, 128 directives. |
| Color & contrast | Explicit sRGB hex/RGB/HSL, alpha over an opaque canvas, conversion and unrounded WCAG text-contrast decisions. No overall accessibility claim. 256 bytes/color. |

## Implementation conventions

Each added tool has one `internal/app/tool_<slug>.go` registration, one
`internal/web/static/tools/<slug>.js` module and a focused browser test file.
Shared registry, shell, lifecycle, styling and catalogs keep the tools consistent.
Existing direct URLs, signed identity and shared account assets remain intact.

### Module contract

- Go: `func init() { registerTool(Tool{Slug: "slug", Name: "...", ...}) }`.
  Use `selectField` and `inputField`; kinds: textarea/text/password/number/checkbox.
  Select values are English source strings. Fields can set `Value` for initial
  non-sensitive defaults; number fields have no shared default or min/max.
- JS: export `sample` (object mapping field IDs to strings), and
  `run(fields, action)` returning or resolving `{text, rows?, warning?}`.
  `fields` maps IDs to strings (checkbox values are "true"/"false"). Import
  existing bounds/helpers from `../tools.js`. Inputs <=1 MiB, output <=4 MiB;
  impose tighter work limits when needed. Never cache user data at module scope.
- Optional JS `mount({root, node, t, feedback})` initializes UI controls and may
  return cleanup. Optional `render(result,{extra,node,t,feedback})` adds safe
  DOM output, previews or download controls. The shell runs this only after checking
  generation. Use textContent, never render pasted HTML/XML/SVG. Trusted QR
  generator SVG output may be downloaded; preview through canvas or an image data URL.
- The shell imports modules on demand. Tools run in a cancellable dedicated worker by
  default. List tools needing DOM APIs in `needsDOM` in `extensions.js`.
- Tests: create `internal/app/tool_<slug>_test.go`, package app, with
  `testToolBrowser(t, "slug", js)`; helper navigates an authenticated production
  page with CSP, defines `tool = await import('/static/tools/slug.js')`, and
  provides the browser Helpers (`assert`, `el`, `wait`, `click`). Test known
  vectors, malformed/bounded input and the actual tool action, not only helpers.
- Translations: keep `internal/locale/hu.json` and `internal/web/static/hu.json`
  identical. Include tool names, descriptions, fields, options, feedback and notes;
  preserve existing common terminology. Per-tool translation fragments used
  during parallel implementation were merged into these two catalogs.
- Dependencies: prefer platform/existing modules; research maintained libraries
  before custom parsers. Vendor only used browser ESM with explicit .js imports,
  pinned version, license and provenance/integrity. Own vendor/<library>/ and
  licenses/<library>-LICENSE; update the shared manifest and third-party notices.
  No eval, remote resolution, CDN runtime or Node requirement.
- Register the slug in the category order in `internal/app/tools.go` and the
  explicit local import map in `extensions.js`. Match the shared lifecycle and
  bounds; update rendered browser coverage and exact footer limits. Publication
  and deployment require separate authorization.
