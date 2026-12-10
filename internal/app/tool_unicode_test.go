package app

import "testing"

func TestToolUnicode(t *testing.T) {
	testToolBrowser(t, "unicode", `
const inspect=input=>tool.run({input},'inspect');
const row=(result,name)=>result.rows.find(item=>item[0]===name)?.[1];
const basic=inspect('Aé🙂');
assert(row(basic,'UTF-16 code units')==='4'&&row(basic,'Unicode code points')==='3'&&row(basic,'Grapheme clusters')==='3'&&row(basic,'UTF-8 bytes')==='7','separate code unit, scalar, grapheme and byte counts');
assert(basic.text.includes('U+00E9 | c3 a9')&&basic.text.includes('2 | U+1F642 | f0 9f 99 82'),'UTF8 and UTF16 offset vectors');
const combining=inspect('e\u0301');
assert(row(combining,'Grapheme clusters')==='1'&&row(combining,'Unicode code points')==='2','combining sequence is one grapheme');
assert(combining.text.includes('Combining mark')&&row(combining,'NFC').startsWith('Changed:'),'combining character inspection and normalization');
assert(row(inspect('👩‍💻'),'Grapheme clusters')==='1','ZWJ emoji grapheme');
const hidden=inspect('\t\n \u00a0\u200b\u202e');
assert(hidden.text.includes('Control')&&hidden.text.includes('Whitespace')&&hidden.text.includes('Format / invisible'),'explicit invisible categories');
assert(hidden.text.includes('\\u{202E}')&&!hidden.text.includes('\u202e'),'bidi control escaped in inspection');
assert(tool.run({input:'e\u0301',normalization:'NFC'},'normalize').text==='é','NFC composition');
assert(tool.run({input:'é',normalization:'NFD'},'normalize').text==='e\u0301','NFD decomposition');
assert(tool.run({input:'①',normalization:'NFKC'},'normalize').text==='1','compatibility composition');
assert(tool.run({input:'ﬀ',normalization:'NFKD'},'normalize').text==='ff','compatibility decomposition');
assert(row(inspect('é'),'NFC')==='Unchanged','unchanged normalization disclosed');
assert(row(inspect('\r\n'),'Grapheme clusters')==='1','CRLF grapheme');
const limited=inspect('a'.repeat(513));
assert(limited.text.split('\n').length===513&&limited.warning.includes('truncated')&&row(limited,'Unicode code points')==='513','bounded details retain full counts');
for(const fields of [{input:''},{input:'\ud800'},{input:'\udc00'},{input:'x\ud800y'},{input:'x'.repeat((64<<10)+1)},{input:'x',normalization:'invalid'}]){
 let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'malformed or oversized input rejected');
}
let limitedBytes=false;try{inspect('é'.repeat((64<<10)/2+1))}catch{limitedBytes=true}assert(limitedBytes,'limit measures UTF8 bytes');
el('#load-sample').click();await wait(()=>el('#input').value.includes('Cafe'));
el('[data-action="inspect"]').click();await wait(()=>el('#result').textContent.includes('U+200B'));
assert(!el('#feedback').classList.contains('error'),'production worker inspection succeeds');
el('[data-action="normalize"]').click();await wait(()=>el('#result code')?.textContent.startsWith('Café'));
assert(el('#result code').textContent==='Café\t👩‍💻\u00a0\u200b\n','production normalization retains literal data');
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear removes input/output');
`)
}
