package app

import "testing"

func TestToolEncoding(t *testing.T) {
	testToolBrowser(t, "encoding", `
const run=(input,mode,operation='Encode')=>tool.run({input,mode,operation});
assert(run('árvíz🙂','Base64').text==='w6FydsOtevCfmYI=','original Unicode Base64 vector');
assert(run('w6FydsOtevCfmYI=','Base64','Decode').text==='árvíz🙂','original Unicode Base64 decode');
assert(run('??>','Base64URL').text==='Pz8-','Base64URL alphabet and unpadded form');
assert(run('Pz8-','Base64URL','Decode').text==='??>','Base64URL roundtrip');
assert(run('a b/é?','URL component').text==='a%20b%2F%C3%A9%3F','URL component encode');
assert(run('a%20b%2F%C3%A9%3F','URL component','Decode').text==='a b/é?','URL component decode');
assert(run('árvíz🙂\r\n\0','Hex / UTF-8').text==='c3a17276c3ad7af09f99820d0a00','exact UTF-8 hex vector');
assert(run('C3 A1 72 76 C3 AD 7A\nF0 9F 99 82 0D0A00','Hex / UTF-8','Decode').text==='árvíz🙂\r\n\0','hex groups, uppercase, CRLF and NUL');
assert(run('efbbbf41','Hex / UTF-8','Decode').text==='\ufeffA','UTF8 BOM preserved');
assert(run('','Hex / UTF-8','Decode').text==='','empty bytes decode to empty text');
assert(run(' &<>"\'é🙂','HTML entities').text===' &amp;&lt;&gt;&quot;&apos;é🙂','HTML UTF8 escaping');
assert(run('&copy; &eacute; &NotEqualTilde; &#x1F642;','HTML entities','Decode').text==='© é ≂̸ 🙂','complete named/numeric HTML references');
assert(run('&amp;lt; &unknown; &copy','HTML entities','Decode').text==='&lt; &unknown; ©','single-pass, unknown and legacy HTML semantics');
assert(run('x\r\ny\0','HTML entities','Decode').text==='x\r\ny\0','non-reference text is preserved');
assert(run('&#0;&#xD800;&#x110000;','HTML entities','Decode').text==='���','HTML replacement rules explicitly disclosed');
for(const [input,mode]of [['YR==','Base64'],['SGVsbG8','Base64'],['!!!!','Base64'],['a','Base64URL'],['a=','Base64URL'],['/w==','Base64'],['%zz','URL component'],['%C0%AF','URL component'],['0','Hex / UTF-8'],['abc','Hex / UTF-8'],['gg','Hex / UTF-8'],['0x41','Hex / UTF-8'],['c 3','Hex / UTF-8'],['c3\va9','Hex / UTF-8'],['c0af','Hex / UTF-8'],['eda080','Hex / UTF-8'],['f4908080','Hex / UTF-8'],['ff','Hex / UTF-8']]){
 let failed=false;try{run(input,mode,'Decode')}catch{failed=true}assert(failed,'malformed encoded bytes rejected: '+mode);
}
for(const fields of [{input:'x',mode:'unknown'},{input:'x',operation:'unknown'},{input:'\ud800',mode:'Hex / UTF-8'},{input:'\udc00',mode:'HTML entities'},{input:'x'.repeat((1<<20)+1),mode:'Hex / UTF-8'}]){
 let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'invalid controls, Unicode or bounds rejected');
}
let outputBound=false;try{run('"'.repeat(1<<20),'HTML entities')}catch{outputBound=true}assert(outputBound,'escaped output cap');
const dangerous='</textarea><img src="https://example.invalid/sentinel" onerror="alert(1)"><script>alert(1)</script>';
assert(run(dangerous,'HTML entities','Decode').text===dangerous,'literal markup is data');
assert(run(run(dangerous,'HTML entities').text,'HTML entities','Decode').text===dangerous,'encoded markup remains data');
const originalCreate=document.createElement;document.createElement=()=>{throw Error('DOM unavailable')};
try{assert(run('&copy;','HTML entities','Decode').text==='©','HTML decoding never needs DOM');}finally{document.createElement=originalCreate;}
el('#load-sample').click();await wait(()=>el('#input').value==='Hello, world!');el('[data-action="run"]').click();
await wait(()=>document.querySelector('#result code')?.textContent==='SGVsbG8sIHdvcmxkIQ==');
for(const [mode,operation,input,expected]of [['HTML entities','Decode','&lt;img src="https://example.invalid/sentinel"&gt;', '<img src="https://example.invalid/sentinel">'],['Hex / UTF-8','Decode','c3a9 f09f9982','é🙂']]){
 el('#mode').value=mode;el('#mode').dispatchEvent(new Event('change',{bubbles:true}));el('#operation').value=operation;el('#input').value=input;el('[data-action="run"]').click();
 await wait(()=>document.querySelector('#result code')?.textContent===expected);
 assert(!el('#feedback').classList.contains('error'),'production worker encoding succeeds');
 assert(!el('#result').querySelector('img,script,textarea'),'output is text only');
}
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear removes encoding input/output');
`)
}
