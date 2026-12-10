package app

import "testing"

func TestToolIP(t *testing.T) {
	testToolBrowser(t, "ip", `
const inspect=input=>tool.run({input},'inspect');
const row=(result,name)=>result.rows.find(r=>r[0]===name)?.[1];
const v4=inspect('192.0.2.130/24');
assert(v4.text==='192.0.2.0/24','host bits are normalized to the parent network');
assert(row(v4,'First address')==='192.0.2.0'&&row(v4,'Last address')==='192.0.2.255','IPv4 range');
assert(row(v4,'Subnet mask')==='255.255.255.0'&&row(v4,'Wildcard mask')==='0.0.0.255','IPv4 masks');
assert(row(v4,'Usable hosts')==='254'&&row(v4,'First usable host')==='192.0.2.1'&&row(v4,'Last usable host')==='192.0.2.254','conventional host range');
const p2p=inspect('192.0.2.1/31');
assert(row(p2p,'Usable hosts')==='2'&&row(p2p,'First usable host')==='192.0.2.0'&&row(p2p,'Last usable host')==='192.0.2.1','RFC3021 point-to-point hosts');
assert(row(p2p,'Broadcast')==='Not applicable for /31 or /32','no point-to-point broadcast');
const host=inspect('192.0.2.1');assert(host.text==='192.0.2.1/32'&&row(host,'Usable hosts')==='1','single host prefix');
assert(row(inspect('0.0.0.0/0'),'Total addresses')==='4294967296','IPv4 zero prefix');
const v6=inspect('2001:0DB8:0000:0000:ABCD:0000:0000:0001/64');
assert(v6.text==='2001:db8::/64','IPv6 normalization and host-bit clearing');
assert(row(v6,'Normalized address')==='2001:db8::abcd:0:0:1','RFC5952 leftmost compression tie');
assert(row(v6,'Last address')==='2001:db8::ffff:ffff:ffff:ffff'&&row(v6,'Total addresses')==='18446744073709551616','IPv6 exact /64 range');
assert(!v6.rows.some(r=>r[0]==='Broadcast'),'IPv6 has no broadcast');
assert(row(inspect('::/0'),'Total addresses')==='340282366920938463463374607431768211456','IPv6 /0 BigInt count');
assert(inspect('::1').text==='::1/128','IPv6 single address');
const mapped=inspect('::ffff:192.0.2.1');assert(row(mapped,'Address family')==='IPv6'&&row(mapped,'Mapped IPv4 address')==='192.0.2.1','mapped address stays IPv6');
for(const candidate of ['192.0.2.0','192.0.2.255','192.0.2.42'])assert(tool.run({input:'192.0.2.0/24',candidate},'membership').text==='In network.','inclusive membership');
assert(tool.run({input:'192.0.2.0/24',candidate:'192.0.3.0'},'membership').text==='Not in network.','outside membership');
assert(tool.run({input:'2001:db8::/32',candidate:'2001:db8:ffff::1'},'membership').text==='In network.','IPv6 membership');
assert(tool.run({input:'::ffff:192.0.2.0/120',candidate:'192.0.2.1'},'membership').warning.includes('different IP versions'),'no implicit mapped conversion');
assert(tool.run({input:'192.0.2.130/24',prefix:'26'},'split').text==='192.0.2.0/26\n192.0.2.64/26\n192.0.2.128/26\n192.0.2.192/26','complete IPv4 subnet split');
assert(tool.run({input:'2001:db8::/126',prefix:'128'},'split').text==='2001:db8::/128\n2001:db8::1/128\n2001:db8::2/128\n2001:db8::3/128','IPv6 subnet split');
assert(tool.run({input:'0.0.0.0/0',prefix:'8'},'split').text.split('\n').length===256,'256-subnet bound includes all results');
for(const input of ['127.1','2130706433','0177.0.0.1','0x7f.0.0.1','192.168.01.1','256.0.0.1','1.2.3','1.2.3.4:80','[::1]','fe80::1%eth0','::ffff:010.0.0.1','1:2:3:4:5:6:7:8:9','192.0.2.1/33','::/129','::/-1','::/01','::/1/2','http://example.com','x'.repeat(257)]){
 let failed=false;try{inspect(input)}catch{failed=true}assert(failed,'strict invalid IP/CIDR rejected: '+input.slice(0,40));
}
for(const fields of [{input:'192.0.2.0/24',prefix:'23'},{input:'::/0',prefix:'128'},{input:'0.0.0.0/0',prefix:'9'},{input:'192.0.2.0/24',prefix:'abc'}]){
 let failed=false;try{tool.run(fields,'split')}catch{failed=true}assert(failed,'invalid or excessive split rejected');
}
el('#load-sample').click();await wait(()=>el('#input').value==='192.0.2.130/24');el('[data-action="inspect"]').click();
await wait(()=>el('#result').textContent.includes('192.0.2.0/24'));
assert(el('#result').textContent.includes('254')&&!el('#feedback').classList.contains('error'),'production inspection succeeds');
el('[data-action="membership"]').click();await wait(()=>el('#result').textContent.includes('In network.'));
el('[data-action="split"]').click();await wait(()=>el('#result').textContent.includes('192.0.2.192/26'));
el('#clear').click();assert(!el('#input').value&&!el('#candidate').value&&!el('#prefix').value&&!!document.querySelector('.output-empty'),'Clear removes all input/results');
`)
}
