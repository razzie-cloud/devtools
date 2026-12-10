import '../vendor/x509/reflection.js';
import {X509Certificate, SubjectAlternativeNameExtension} from '../vendor/x509/index.js';
import {bounded, outputLimit, unbase64, hex} from '../tools.js';

export const sample = {input: `-----BEGIN CERTIFICATE-----
MIIB/jCCAaOgAwIBAgIUHLi+fG7sJkWsTjo+cgq4Byr4qXEwCgYIKoZIzj0EAwIw
NzEZMBcGA1UEAwwQZGV2dG9vbHMuZXhhbXBsZTEaMBgGA1UECgwRUmF6emllIENs
b3VkIHRlc3QwHhcNMjYxMjA5MjAzMzI0WhcNMjcxMjA5MjAzMzI0WjA3MRkwFwYD
VQQDDBBkZXZ0b29scy5leGFtcGxlMRowGAYDVQQKDBFSYXp6aWUgQ2xvdWQgdGVz
dDBZMBMGByqGSM49AgEGCCqGSM49AwEHA0IABCMbDXeTF+FgcjOLsBku92tKBz4o
XjZAL1URnVWmeUcnab5cCJxH1M7V/fJzEC+cv8NBgRuu+QqO+n70NJbilUOjgYww
gYkwHQYDVR0OBBYEFC+BBuvb451UTM+0e9Ql22fByaQxMFoGA1UdEQRTMFGCEGRl
dnRvb2xzLmV4YW1wbGWCDiouZXhhbXBsZS50ZXN0hwTAAAIKhxAgAQ24AAAAAAAA
AAAAAAABhhVodHRwczovL2V4YW1wbGUudGVzdC8wDAYDVR0TAQH/BAIwADAKBggq
hkjOPQQDAgNJADBGAiEA4M5DCIMGRNLprq+1N0XsuLKZAH8Rv5q0GWZBpP73Q/cC
IQDll4ycWD083Ns25jfBH2inioSLQajz7ZY4+pcoR2lt1Q==
-----END CERTIFICATE-----`};

const warning = 'Unverified. Certificate signatures, chain trust, revocation and hostname matching are not checked. Dates describe the certificate only. No certificate URLs are fetched.';
const limits = 'Paste up to 10 PEM certificates. Each decoded certificate is limited to 64 KiB; the bundle is limited to 256 KiB.';

export function mount({root, node, t}) {
 const note = node('p', t(limits), 'status-note');
 root.querySelector('.panel')?.append(note);
 return () => note.remove();
}

function algorithm(read) {
 try {
  const value = read();
  return [value.name, value.namedCurve, value.modulusLength ? value.modulusLength + ' bits' : '', value.hash?.name].filter(Boolean).join(' / ') || 'Unsupported algorithm';
 } catch { return 'Unsupported algorithm'; }
}

export async function run(fields, action = 'inspect') {
 if (action !== 'inspect') throw Error('Choose Inspect for certificates.');
 const input = bounded(fields.input || '', 256 << 10);
 if (/-----BEGIN (?:[A-Z ]*PRIVATE KEY|CERTIFICATE REQUEST|X509 CRL)-----/.test(input)) throw Error('Paste certificates only. Private keys, requests and revocation lists are not supported.');
 const blocks = [];
 const remainder = input.replace(/-----BEGIN CERTIFICATE-----([\s\S]*?)-----END CERTIFICATE-----/g, (pem, body) => {
  blocks.push(body); return '';
 });
 if (!blocks.length || remainder.trim()) throw Error('Enter PEM certificates without extra text.');
 if (blocks.length > 10) throw Error('Certificate bundles are limited to 10 certificates.');
 const output = [];
 const now = Date.now();
 for (const [index, body] of blocks.entries()) {
  let certificate, der;
  try {
   der = unbase64(body.replace(/[ \t\r\n]/g, ''));
   if (!der.length || der.length > 64 << 10) throw Error();
   certificate = new X509Certificate(der, {berOptions: {maxDepth: 32, maxNodes: 5000, maxContentLength: 64 << 10}});
  } catch { throw Error('A certificate is malformed, exceeds 64 KiB or exceeds the ASN.1 parsing limits.'); }
  let names;
  try { names = certificate.getExtension(SubjectAlternativeNameExtension)?.names.toJSON() || []; }
  catch { throw Error('A certificate has malformed subject alternative names.'); }
  const before = certificate.notBefore, after = certificate.notAfter;
  if (!Number.isFinite(before.getTime()) || !Number.isFinite(after.getTime()) || after < before) throw Error('A certificate has invalid validity dates.');
  const observed = now < before.getTime() ? 'Not yet within its date interval' : now > after.getTime() ? 'Past its date interval' : 'Within its date interval';
  const fingerprint = hex(new Uint8Array(await crypto.subtle.digest('SHA-256', certificate.rawData))).toUpperCase().match(/../g).join(':');
  const lines = [
   'Certificate ' + (index + 1),
   'Subject: ' + certificate.subject,
   'Issuer: ' + certificate.issuer,
   'Serial (hex): ' + certificate.serialNumber,
   'Not before (UTC): ' + before.toISOString(),
   'Not after (UTC): ' + after.toISOString(),
   'Observed dates: ' + observed + ' (unverified)',
   'Public key: ' + algorithm(() => certificate.publicKey.algorithm),
   'Signature algorithm: ' + algorithm(() => certificate.signatureAlgorithm),
   'SHA-256 fingerprint: ' + fingerprint,
   'Subject alternative names:',
   ...(names.length ? names.map(name => '  ' + name.type + ': ' + (typeof name.value === 'string' ? name.value : JSON.stringify(name.value))) : ['  (none)']),
  ];
  output.push(lines.join('\n'));
 }
 return {text: outputLimit(output.join('\n\n')), warning};
}
