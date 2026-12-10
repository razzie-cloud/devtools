# Third-party notices

Go dependencies are pinned by go.mod/go.sum. Browser packages are vendored with
versions, upstream archive URLs and SHA-512 integrity in
internal/web/static/vendor/manifest.json. JSONC parser's relative ESM imports
have explicit .js extensions for native browser loading; source is otherwise
unchanged. PicoCSS and HTMX are exact copies from the platform. License texts
are in licenses/. No package scripts or runtime external assets are used.

The expanded toolbox also uses locally vendored SQL Formatter (including
Nearley), Croner, cRonstrue with its Hungarian locale, YAML, Papa Parse,
qrcode-generator and ipaddr.js. Their versions, upstream archive integrity and
any ESM wrapper adaptations are recorded in the manifest. Parser bodies remain
upstream code; no package scripts run during application builds.

Certificate inspection uses a pinned browser ESM subset of @peculiar/x509,
its ASN.1 dependencies and @abraham/reflection. Exact module URLs, exported
subset, local rewrites and SHA-256 digests are recorded in
internal/web/static/vendor/x509/provenance.json. These assets load from the app;
there are no runtime CDN requests. All included dependency licenses are in
licenses/ with an x509- prefix.

Passphrases use the EFF Large Wordlist (2016-07-18), by the Electronic Frontier
Foundation, under CC BY 4.0: https://www.eff.org/dice. The adapted local module
omits the dice indices and retains the original word order. Source and adapted
hashes are recorded in the manifest; attribution and license are retained in
licenses/eff-wordlist-LICENSE.

HTML entity conversion uses the entities package's native ESM decoder and UTF-8
escaping modules (BSD-2-Clause). Only the required dependency closure is vendored;
version, archive integrity and file hashes are recorded in the manifest.
