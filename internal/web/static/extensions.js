// Keep imports explicit so tool code is local, embedded and independently loaded.
const modules = {
 'json-explorer': () => import('./tools/json-explorer.js'),
 convert: () => import('./tools/convert.js'),
 sql: () => import('./tools/sql.js'),
 xml: () => import('./tools/xml.js'),
 numbers: () => import('./tools/numbers.js'),
 text: () => import('./tools/text.js'),
 unicode: () => import('./tools/unicode.js'),
 regex: () => import('./tools/regex.js'),
 encoding: () => import('./tools/encoding.js'),
 qr: () => import('./tools/qr.js'),
 cron: () => import('./tools/cron.js'),
 ip: () => import('./tools/ip.js'),
 certificates: () => import('./tools/certificates.js'),
 passwords: () => import('./tools/passwords.js'),
 chmod: () => import('./tools/chmod.js'),
 http: () => import('./tools/http.js'),
 colors: () => import('./tools/colors.js'),
};
export const hasExtension = slug => Object.hasOwn(modules, slug);
export const loadExtension = slug => modules[slug]();
export const needsDOM = slug => ['xml', 'colors'].includes(slug);
