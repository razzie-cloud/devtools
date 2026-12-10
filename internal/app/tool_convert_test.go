package app

import "testing"

func TestToolConvert(t *testing.T) {
	testToolBrowser(t, "convert", `
 const convert=(mode,input,extra={})=>tool.run({mode,input,...extra}).text;
 const fails=(mode,input,extra={})=>{let failed=false;try{convert(mode,input,extra)}catch{failed=true}assert(failed,'must reject '+mode+' '+input.slice(0,40));};
 assert(JSON.parse(convert('YAML to JSON','name: devtools\nenabled: true\nports: [8080, 8443]')).ports[1]===8443,'YAML typed values');
 assert(convert('JSON to YAML','{"name":"devtools","enabled":true}').includes('name: devtools'),'JSON to YAML');
 assert(JSON.parse(convert('YAML to JSON','__proto__: {polluted: true}\nconstructor: retained')).__proto__.polluted===true,'prototype-like keys are data');
 assert(!Object.prototype.polluted,'no prototype pollution');
 assert(JSON.parse(convert('YAML to JSON','value: 0.1')).value===0.1,'ordinary decimal');
 assert(JSON.parse(convert('YAML to JSON','value: 0x10')).value===16,'exact hexadecimal integer');
 for(const input of ['value: 9007199254740993','value: 0.1234567890123456789','value: .nan','value: 1e999','value: -0','a: &x [1]\nb: *x','a: !unknown value','a: !!str value','a: 1\na: 2','? [a, b]\n: value','<<: {a: 1}','%YAML 1.1\n---\na: yes','a: 1\n---\nb: 2'])fails('YAML to JSON',input);
 for(const input of ['{"a":9007199254740993}','{"a":0.1234567890123456789}','{"a":1e999}','{"a":-0}','{"a":1,"a":2}','[1,]'])fails('JSON to YAML',input);
 const csv='name,note\r\n"A, B","two\nlines"\r\n"quote","a ""word"""\r\n';
 const records=JSON.parse(convert('CSV to JSON',csv));assert(records.length===2&&records[0].name==='A, B'&&records[0].note==='two\nlines'&&records[1].note==='a "word"','CSV quoting/newlines');
 const numeric=JSON.parse(convert('CSV to JSON','id,enabled\n9007199254740993,true'));assert(numeric[0].id==='9007199254740993'&&numeric[0].enabled==='true','CSV cells remain strings');
 const proto=JSON.parse(convert('CSV to JSON','__proto__,constructor\ndata,value'));assert(proto[0].__proto__==='data'&&proto[0].constructor==='value','CSV prototype keys');
 assert(JSON.parse(convert('CSV to JSON','a;b\n1;2',{delimiter:'Semicolon'}))[0].b==='2','explicit delimiter');
 assert(JSON.parse(convert('CSV to JSON','1,2\n3,4',{shape:'Row arrays'}))[1][0]==='3','headerless rows');
 for(const input of ['a,a\n1,2',' ,b\n1,2','a,b\n1','a,b\n"unclosed,2'])fails('CSV to JSON',input);
 const encoded=convert('JSON to CSV','[{"name":"a,b","empty":null,"active":true}]');assert(encoded.includes('"a,b",,"true"'),'CSV scalar conversion: '+encoded);
 assert(convert('JSON to CSV','[["a",1],["b",2]]',{shape:'Row arrays'}).startsWith('"a","1"'),'array CSV');
 for(const input of ['[]','[{"a":1},{"b":2}]','[{"a":{"nested":1}}]','[{"a":[1]}]','[{"a":9007199254740993}]'])fails('JSON to CSV',input);
 fails('JSON to CSV','[[1],[1,2]]',{shape:'Row arrays'});
 fails('YAML to JSON','a'.repeat((1<<20)+1));
 fails('JSON to YAML','['.repeat(65)+'0'+']'.repeat(65));
 el('#load-sample').click();el('[data-action="convert"]').click();await wait(()=>el('#result').textContent.includes('8080'));assert(!el('#feedback').classList.contains('error'),'actual conversion succeeds');
 el('#mode').value='CSV to JSON';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));el('#input').value='a,b\n1,2';el('[data-action="convert"]').click();await wait(()=>el('#result').textContent.includes('"1"'));assert(!el('#delimiter').parentElement.hidden,'CSV options shown');
 el('#clear').click();assert(!el('#input').value&&!el('#result').textContent.includes('"1"'),'clear discards converter data');
 `)
}
