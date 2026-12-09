# Third-party notices

Go dependencies are pinned by go.mod/go.sum. Browser packages are vendored with
versions, upstream archive URLs and SHA-512 integrity in
internal/web/static/vendor/manifest.json. JSONC parser's relative ESM imports
have explicit .js extensions for native browser loading; source is otherwise
unchanged. PicoCSS and HTMX are exact copies from the platform. License texts
are in licenses/. No package scripts or runtime external assets are used.
