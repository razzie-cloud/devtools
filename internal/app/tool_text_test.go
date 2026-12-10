package app

import "testing"

func TestToolText(t *testing.T) {
	testToolBrowser(t, "text", `
const run=(input,mode='Analyze',extra={})=>tool.run({input,mode,...extra});
const row=(result,name)=>result.rows.find(item=>item[0]===name)?.[1];
const counts=run('Aé🙂\r\n\r\n ');
assert(counts.text==='Aé🙂\r\n\r\n ','analysis preserves input exactly');
assert(row(counts,'UTF-16 code units')==='9'&&row(counts,'Unicode code points')==='8'&&row(counts,'UTF-8 bytes')==='12','exact unit/point/byte counts');
assert(row(counts,'Lines')==='3'&&row(counts,'Empty lines')==='1'&&row(counts,'Whitespace-only lines')==='1','explicit line categories');
assert(row(run(''),'Lines')==='0'&&row(run('\n'),'Lines')==='1'&&row(run('\n\n'),'Lines')==='2','empty/final line count semantics');
assert(row(run('a\r\nb\n'),'Final line separator')==='LF','mixed-input final separator measured exactly');
assert(run('B\na\nA\nb\n','Sort ascending').text==='A\nB\na\nb\n','deterministic UTF16 lexical sort');
assert(run('B\na\nA\nb\n','Sort descending').text==='b\na\nB\nA\n','descending lexical sort');
assert(run('a\nA\nb\nB','Sort descending',{comparison:'Ignore case'}).text==='b\nB\na\nA','equal comparison keys retain original order');
assert(run('b\r\na\r\n','Sort ascending').text==='a\r\nb\r\n','CRLF and terminal separator retained');
assert(run('b\ra','Sort ascending').text==='a\rb','CR separator and unterminated final line retained');
assert(run('A\na\nA\n a \n\n\n','Deduplicate lines').text==='A\na\n a \n\n','exact dedup retains spaces and one empty line');
assert(run('A\na\nB\nb','Deduplicate lines',{comparison:'Ignore case'}).text==='A\nB','ignore-case dedup keeps first spelling');
assert(run('\n \n\t\na\n','Sort ascending',{blanks:'Remove empty lines'}).text==='\t\n \na\n','empty removal preserves whitespace-only content');
assert(run('\n\n','Deduplicate lines').text==='\n','dedup retains one terminated empty line');
assert(run('\n\n','Deduplicate lines',{blanks:'Remove empty lines'}).text==='','removing all lines adds no separator');
assert(run('Straße\r\nÄrvíz🙂','Uppercase').text==='STRASSE\r\nÄRVÍZ🙂','Unicode uppercase preserves layout and may expand');
assert(run('İSTANBUL\nΣ','Lowercase').text==='i\u0307stanbul\nσ','Unicode default lowercase, no locale guesses');
const identifiers='XMLHttpRequest firstName\r\nÉcole Déjà-vu\r\n';
assert(run(identifiers,'snake_case').text==='xml_http_request_first_name\r\nécole_déjà_vu\r\n','acronym, camel and Unicode boundaries');
assert(run('firstName URLValue','kebab-case').text==='first-name-url-value','kebab boundaries');
assert(run('hello_world HTTPServer','camelCase').text==='helloWorldHttpServer','camel case');
assert(run('hello_world HTTPServer','PascalCase').text==='HelloWorldHttpServer','Pascal case');
assert(run('a\u0301B 👩‍💻','snake_case').text==='a\u0301_b','combining marks stay with letters and other separators are explicitly discarded');
for(const fields of [{input:'x',mode:'invalid'},{input:'\ud800'},{input:'é'.repeat((256<<10)/2+1)},{input:'\n'.repeat(20001)},{input:'a\r\nb\n',mode:'Sort ascending'},{input:'a',mode:'Deduplicate lines',comparison:'invalid'},{input:'a',mode:'Sort ascending',blanks:'invalid'}]) {
 let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'malformed/oversized or unsupported input rejected');
}
assert(run('a\r\nb\n','Uppercase').text==='A\r\nB\n','whole-text casing preserves mixed line endings');
el('#load-sample').click();await wait(()=>el('#input').value.includes('Banana'));
assert(!el('#comparison').parentElement.hidden,'line controls shown');el('[data-action="run"]').click();
await wait(()=>document.querySelector('#result code')?.textContent==='\nBanana\nBanana\napple\nÁrvíz\n');
assert(!el('#feedback').classList.contains('error'),'production worker succeeds');
el('#mode').value='camelCase';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(el('#comparison').parentElement.hidden&&el('#blanks').parentElement.hidden,'irrelevant line controls hidden');
el('#input').value='hello_world';el('[data-action="run"]').click();await wait(()=>document.querySelector('#result code')?.textContent==='helloWorld');
el('#input').value='\n\n';el('#mode').value='Deduplicate lines';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));el('#blanks').value='Remove empty lines';el('[data-action="run"]').click();await wait(()=>el('#result').copyText==='');assert(el('#result code').textContent==='','empty transformed output remains exactly empty');
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear removes text/results');
`)
}
