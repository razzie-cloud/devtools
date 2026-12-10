package app

import "testing"

func TestToolCertificates(t *testing.T) {
	testToolBrowser(t, "certificates", `
const result=await tool.run(tool.sample);
assert(result.text.includes('CN=devtools.example'),'subject');
assert(result.text.includes('O=Razzie Cloud test'),'issuer/name');
assert(result.text.includes('2026-12-09T20:33:24.000Z')&&result.text.includes('2027-12-09T20:33:24.000Z'),'validity in UTC');
assert(result.text.includes('devtools.example')&&result.text.includes('*.example.test'),'DNS SANs');
assert(result.text.includes('192.0.2.10')&&result.text.includes('2001:db8::1'),'IP SANs');
assert(result.text.includes('https://example.test/'),'URI SAN retained as text');
assert(result.text.includes('ECDSA')&&result.text.includes('P-256')&&result.text.includes('SHA-256'),'algorithms');
assert(result.text.includes('2C:22:99:EC:3A:41:97:35:D3:45:D9:F3:7A:38:63:B9:4C:5A:74:12:6D:28:52:1F:77:98:8E:70:51:7F:27:24'),'OpenSSL SHA256 vector');
assert(result.warning.startsWith('Unverified.'),'no trust claim');
const bundle=await tool.run({input:tool.sample.input+'\n'+tool.sample.input});assert(bundle.text.includes('Certificate 2'),'PEM bundles');
const {base64,unbase64}=await import('/static/tools.js');
const body=tool.sample.input.replace(/-----[^\n]+-----/g,'').replace(/\s/g,'');
const der=unbase64(body),trailing=new Uint8Array(der.length+1);trailing.set(der);
const badDER='-----BEGIN CERTIFICATE-----\n'+base64(trailing)+'\n-----END CERTIFICATE-----';
for(const input of ['', 'not a certificate',tool.sample.input+' trailing', '-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----', '-----BEGIN CERTIFICATE-----\n!!!!\n-----END CERTIFICATE-----',badDER,Array(11).fill(tool.sample.input).join('\n'),'x'.repeat((256<<10)+1)]) {
 let failed=false;try{await tool.run({input})}catch{failed=true}assert(failed,'malformed/oversized/private input rejected');
}
el('#load-sample').click();await wait(()=>el('#input').value.includes('BEGIN CERTIFICATE'));el('[data-action="inspect"]').click();
await wait(()=>el('#result').textContent.includes('SHA-256 fingerprint'));
assert(!el('#feedback').classList.contains('error'),'production worker');
assert(!document.querySelector('#result a'),'certificate URIs are plain text');
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear');
`)
}
