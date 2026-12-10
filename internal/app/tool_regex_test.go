package app

import "testing"

func TestToolRegex(t *testing.T) {
	testToolBrowser(t, "regex", `
const tick=String.fromCharCode(96);
const evaluate=(fields,action='run')=>new Promise((resolve,reject)=>{
 const worker=new Worker('/static/worker.js',{type:'module'});
 const timer=setTimeout(()=>{worker.terminate();reject(Error('regex vector timed out'));},1500);
 worker.onmessage=({data})=>{clearTimeout(timer);worker.terminate();resolve(data);};
 worker.onerror=()=>{clearTimeout(timer);worker.terminate();reject(Error('regex worker failed'));};
 worker.postMessage({tool:'regex',fields,action});
});
const result=async fields=>{const data=await evaluate(fields);assert(!data.error,'worker result: '+data.error);return data.result;};
const reject=async(fields,message)=>{const data=await evaluate(fields);assert(data.error&&(!message||data.error.includes(message)),'rejected: '+message);};
let guarded=false;try{tool.run({input:'a',pattern:'a'})}catch{guarded=true}assert(guarded,'main-thread evaluation forbidden');
let data=await result({input:'Ada 42 Lin 7',pattern:'(?<name>[A-Za-z]+) (\\d+)',flags:'gd'});
let matches=JSON.parse(data.text);assert(matches.length===2&&matches[0].index===0&&matches[1].index===7,'global offsets');
assert(matches[0].captures[1]==='42'&&matches[0].named.name==='Ada','captures and named groups');
assert(matches[0].indices[2][0]===4&&matches[0].indices[2][1]===6,'capture indices');
assert(JSON.parse((await result({input:'aa',pattern:'a',flags:''})).text).length===1,'first match without global');
assert((await result({input:'ba',pattern:'a',flags:'y'})).text==='No matches.','sticky starts at zero');
assert(JSON.parse((await result({input:'🙂',pattern:'(?=)',flags:'gu'})).text).map(m=>m.index).join(',')==='0,2','zero-length Unicode advancement');
assert(JSON.parse((await result({input:'🙂',pattern:'(?=)',flags:'g'})).text).map(m=>m.index).join(',')==='0,1,2','UTF16 advancement without Unicode flag');
assert(JSON.parse((await result({input:'a',pattern:'(a)|(b)',flags:''})).text)[0].captures[1]===null,'unmatched capture');
assert((await result({input:'ab ab',pattern:'(?<first>a)(b)',flags:'g',mode:'Replace',replacement:'$2-$<first>-$$-$&'})).text==='b-a-$-ab b-a-$-ab','native replacement tokens');
assert((await result({input:'abc',pattern:'b',flags:'',mode:'Replace',replacement:"[$"+tick+"][$&][$']"})).text==='a[a][b][c]c','prefix and suffix replacement');
assert((await result({input:'a',pattern:'(a)',flags:'',mode:'Replace',replacement:'$12'})).text==='a2','two-digit capture fallback');
assert((await result({input:'a a',pattern:'a',flags:'y',mode:'Replace',replacement:'X'})).text==='X a','sticky replacement resets lastIndex');
assert((await result({input:'a',pattern:'a',flags:'',mode:'Replace',replacement:'line1\nline2'})).text==='line1\nline2','multiline literal replacement');
assert((await result({input:'🙂',pattern:'(?=)',flags:'gu',mode:'Replace',replacement:'|'})).text==='|🙂|','zero-length Unicode replacement');
const limited=await result({input:'a'.repeat(1001),pattern:'a',flags:'g'});assert(limited.rows[0][1]==='1000'&&limited.warning.includes('truncated'),'bounded match report');
for(const fields of [{pattern:'[',input:'a'},{pattern:'a',flags:'gg'},{pattern:'a',flags:'x'},{pattern:'a',flags:'uv'},{pattern:'a'.repeat(4097)},{input:'a'.repeat((256<<10)+1)},{input:'a',pattern:'(a?)'.repeat(65)}])await reject(fields);
await reject({input:'a'.repeat(1001),pattern:'a',flags:'g',mode:'Replace',replacement:'X'},'1,000 matches');
await reject({input:'a'.repeat(1000),pattern:'.',flags:'g',mode:'Replace',replacement:'x'.repeat(4094)+'$'+tick},'4 MiB');
await reject({input:'b'.repeat(10000)+'a'.repeat(1000),pattern:'a',flags:'g',mode:'Replace',replacement:'$'+tick},'4 MiB');
el('#load-sample').click();await wait(()=>el('#input').value.includes('ada@example.com'));
el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('example.org'));
assert(!el('#feedback').classList.contains('error'),'production worker matching');
el('#mode').value='Replace';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(!el('[data-field="replacement"]').hidden,'replacement control visible');
el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('ada at example.com'));
assert(!el('#feedback').classList.contains('error'),'production replacement');
// Catastrophic patterns are submitted only to the production dedicated worker.
el('#pattern').value='^(a+)+$';el('#flags').value='';el('#input').value='a'.repeat(20000)+'!';el('#mode').value='Match';
el('[data-action="run"]').click();await wait(()=>el('[data-action="run"]').disabled);el('#clear').click();
await new Promise(r=>setTimeout(r,2200));assert(!el('#feedback').textContent&&!!document.querySelector('.output-empty'),'Clear cancels worker and late results');
el('#pattern').value='^(a+)+$';el('#input').value='a'.repeat(20000)+'!';el('[data-action="run"]').click();
await wait(()=>el('#feedback').classList.contains('error'));assert(el('#feedback').textContent.includes('two seconds')&&!el('[data-action="run"]').disabled,'worker deadline restores controls');
el('#pattern').value='^(a+)+$';el('#input').value='a'.repeat(20000)+'!';el('[data-action="run"]').click();
await wait(()=>el('[data-action="run"]').disabled);const header=el('.topbar');el('.service-name').click();
await wait(()=>el('#app').dataset.screen==='index');assert(el('.topbar')===header,'navigation remains responsive while worker runs');
await new Promise(r=>setTimeout(r,2200));assert(!el('#feedback').textContent,'navigation suppresses worker output');
`)
}
