# Dev Tools development

Independent `github.com/razzie-cloud/devtools` repository and parent submodule.
Keep service source, assets, Dockerfiles and CI here; parent owns Compose/Caddy,
infra owns Swarm. No push, release or deployment without explicit authorization.

- Read README.md, docs/design.md and docs/verification.md. Mockups are separate
  static fixtures; production is embedded Go templates, local PicoCSS/HTMX and
  native JavaScript modules. Do not add a frontend build pipeline or CDN.
- Mandatory signed Gateway identity: keep internal/gatewayidentity's shared
  verifier/account helper and fixtures synchronized with Files/Notes/Planner.
  No unsigned fallback. Identity assertions stay in server headers. Public
  GET/HEAD assets are exact embedded files; health probes require a private Host.
- No database, broker grants, persistent secrets, input storage or background
  transformation service. Only theme/favorites persist, scoped by verified UUID.
  Clear and tool navigation discard input/output and cancel pending work.
- Nondns input never leaves the browser. DNS is an authenticated same-origin POST
  containing only name/type; use the validated operator endpoint, never user
  URLs. Keep deadlines, concurrency/body/record caps and input-free logs.
- JSON formatting changes only insignificant whitespace, preserves numbers and
  duplicate members, and warns on duplicate decoded names. Use the maintained
  local formatter/scanner. Token inspection stays unverified and separate from
  server authentication; never implement token crypto ourselves.
- Keep official PASETO examples in tests/testdata/ and pinned browser dependency
  provenance/integrity in internal/web/static/vendor/manifest.json. Preserve
  licenses and explicit .js imports needed by native ESM.
- Use the stable #history container for HTMX history; replacing only its inner
  content must replace the tool's state marker too. Preserve direct URLs, header,
  focus, back/forward behavior and empty inputs when revisiting tools.
- Check alignment in both themes at 320/390/768/1440, including control heights,
  pane edges, account visibility and screenshots. Shared account CSS/logo assets
  must remain byte-identical to their platform originals. English locale keys
  fall back naturally; synchronize the Hungarian server/browser catalogs.
- Format Go, build, vet, unit and full race suites. Set CHROMIUM_EXECUTABLE_PATH
  for the browser checks. Tests use disposable loopback Gateway/DNS stubs; never
  test against live auth, storage or resolvers. Build the production image.

## Localization

Every UI change must include English source messages and Hungarian catalog entries,
including accessible labels, configured cards, browser copy and errors. Keep machine
identifiers and user content literal. Catalog files are BCP 47 tags; adding a catalog
registers its language automatically. Backend catalogs live in `internal/locale/`;
browser catalogs live in `internal/web/static/<tag>.json` and are fetched by the
selected tag. Keep the two sets separate, each with its own source keys and
placeholder coverage; add both when adding a language. Browser loading must use
generic language tags and English source fallback, never an English/Hungarian
branch. `static/en.json` is the empty English fallback catalog. Run the module tests (including translation coverage) and the parent's
`make test-localization`; inspect both languages/themes at mobile/tablet/desktop.
