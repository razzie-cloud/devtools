package app

import "testing"

func TestJSONExplorerTool(t *testing.T) {
	testToolBrowser(t, "json-explorer", `
const pointer=(input,pointer)=>tool.run({input,pointer,mode:'JSON Pointer'});
const compare=(input,right)=>tool.run({input,right,mode:'Structural comparison'});
const source='{"foo":["bar","baz"],"":0,"a/b":1,"c%d":2,"e^f":3,"g|h":4,"i\\\\j":5,"k\\\"l":6," ":7,"m~n":8}';
for(const [path,value]of [['/foo/0','"bar"'],['/', '0'],['/a~1b','1'],['/c%d','2'],['/e^f','3'],['/g|h','4'],['/i\\j','5'],['/k"l','6'],['/ ','7'],['/m~0n','8']])assert(pointer(source,path).text===value,'RFC6901 pointer '+path);
assert(pointer(source,'').text===source,'root preserves source');
assert(pointer('{"~1":9}','/~01').text==='9','escape order');
assert(pointer('{"id":9007199254740993,"decimal":0.1234567890123456789,"exp":1e999}','/id').text==='9007199254740993','large integer exact');
assert(pointer('{"decimal":0.1234567890123456789}','/decimal').text==='0.1234567890123456789','decimal exact');
assert(pointer('{"exp":1e999}','/exp').text==='1e999','exponent exact');
assert(pointer('{"__proto__":{"constructor":42}}','/__proto__/constructor').text==='42','prototype keys are data');
assert(pointer('{"a":1,"a":2,"ok":3}','/ok').text==='3','unselected duplicate retained');
assert(pointer('{"a":1,"a":2}','').text==='{"a":1,"a":2}','root duplicate members preserved');
assert(compare('{"b":2,"a":"a"}','{"a":"\\u0061","b":2}').text==='No structural differences.','member order/decoded strings');
assert(compare('{"x":1}','{"x":1.0}').text.includes('Changed "/x"'),'exact number spelling is explicit');
assert(compare('{"x":9007199254740993}','{"x":9007199254740992}').text.includes('9007199254740993'),'no number rounding');
assert(compare('[1,2]','[2,1]').text.includes('Changed "/0"'),'array order matters');
const added=compare('{"a/b":1,"gone":true}','{"a/b":2,"new":null}').text;
assert(added.includes('Changed "/a~1b"')&&added.includes('Removed "/gone"')&&added.includes('Added "/new"'),'pointer difference locations');
assert(compare('{"__proto__":1}','{"__proto__":2}').text.includes('Changed'), 'prototype comparison');
const report=compare(JSON.stringify(Array(201).fill(0)),JSON.stringify(Array(201).fill(1)));
assert(report.rows[0][1]==='200'&&report.warning.includes('truncated'),'bounded report');
for(const [input,path]of [['{"a":1,"\\u0061":2}','/a'],['{}','/missing'],['[0]','/01'],['[0]','/-'],['[0]','/1'],['[0]','/9007199254740993'],['1','/a'],['{}','/~'],['{}','/~2'],['{}','#/a'],['{"a":}', '/a'],['[]','/'+Array(129).fill('0').join('/')]]) {
 let failed=false;try{pointer(input,path)}catch{failed=true}assert(failed,'invalid or ambiguous pointer rejected '+path);
}
for(const [a,b]of [['{"a":1,"a":2}','{}'],['{}','{"a":1,"\\u0061":2}'],['x'.repeat((256<<10)+1),'{}'],['['.repeat(130)+'0'+']'.repeat(130),'{}']]) {
 let failed=false;try{compare(a,b)}catch{failed=true}assert(failed,'unsafe comparison rejected');
}
let limited=false;try{pointer('['+Array(50001).fill(0).join(',')+']','')}catch{limited=true}assert(limited,'syntax node limit');
el('#load-sample').click();await wait(()=>el('#input').value.includes('9007199254740993'));
el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('9007199254740993'));
assert(!el('#feedback').classList.contains('error'),'pointer production action');
assert(el('[data-field="right"]').hidden,'pointer mode hides comparison');
el('#mode').value='Structural comparison';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(!el('[data-field="right"]').hidden&&el('[data-field="pointer"]').hidden,'comparison fields');
el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('Changed'));
assert(el('#result').textContent.includes('/users/0/id'),'comparison production action');
el('#clear').click();assert(!el('#input').value&&!el('#right').value,'clear documents');
`)
}
