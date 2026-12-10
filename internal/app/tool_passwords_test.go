package app

import "testing"

func TestToolPasswords(t *testing.T) {
	testToolBrowser(t, "passwords", `
const base={...tool.sample};
const batch=tool.run({...base,count:'5'});
assert(batch.text.split('\n').length===5,'requested batch count');
assert(batch.text.split('\n').every(s=>/^[a-zA-Z0-9]{20}$/.test(s)),'default alphabet and length');
assert(batch.rows.some(([name,value])=>name==='Generation entropy (bits)'&&value===(20*Math.log2(62)).toFixed(1)),'password entropy uses actual alphabet');
const onlyDigits={...base,lower:'false',upper:'false',digits:'true',input:'8'};
assert(/^\d{8}$/.test(tool.run(onlyDigits).text),'unchecked groups excluded');
assert(/^[!"#$%&'()*+,\-./:;<=>?@[\\\]^_\x60{|}~]{128}$/.test(tool.run({...base,input:'128',lower:'false',upper:'false',digits:'false',symbols:'true'}).text),'ASCII symbol controls');
const original=crypto.getRandomValues;
try{
 let calls=0;
 crypto.getRandomValues=array=>{calls++;array[0]=calls===1?0xffffffff:8;return array;};
 assert(tool.run(onlyDigits).text==='88888888'&&calls===9,'reject incomplete random interval before modulo');
 crypto.getRandomValues=array=>{array[0]=0;return array;};
 const phrase=tool.run({...base,mode:'Passphrase',words:'4',separator:'Space'});
 assert(phrase.text==='abacus abacus abacus abacus','known first EFF word');
 assert(phrase.rows.some(([name,value])=>name==='Generation entropy (bits)'&&value===(4*Math.log2(7776)).toFixed(1)),'passphrase entropy uses EFF list');
 crypto.getRandomValues=array=>{array[0]=7775;return array;};
 assert(tool.run({...base,mode:'Passphrase',words:'4',separator:'Dot'}).text==='zoom.zoom.zoom.zoom','last EFF word and separator');
}finally{crypto.getRandomValues=original;}
const phrase=tool.run({...base,mode:'Passphrase',words:'12',separator:'Underscore'}).text;
assert(phrase.split('_').length===12&&/^[a-z_-]+$/.test(phrase),'twelve EFF words with unambiguous separator');
for(const fields of [
 {...base,input:'7'}, {...base,input:'129'}, {...base,input:'1e2'}, {...base,count:'0'}, {...base,count:'21'},
 {...base,lower:'false',upper:'false',digits:'false',symbols:'false'}, {...base,mode:'Unknown'},
 {...base,mode:'Passphrase',words:'3'}, {...base,mode:'Passphrase',words:'13'}, {...base,mode:'Passphrase',separator:'Hyphen'}, {...base,mode:'Passphrase',separator:'toString'},
]){let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'invalid generation controls rejected');}
el('#load-sample').click();await wait(()=>el('#input').value==='20');el('[data-action="generate"]').click();
await wait(()=>!!document.querySelector('#result code'));
assert(/^[a-zA-Z0-9]{20}$/.test(el('#result code').textContent),'production password action');
el('#mode').value='Passphrase';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(el('[data-field="input"]').hidden&&!el('#words').parentElement.hidden,'mode shows relevant controls');
el('#words').value='6';el('#separator').value='Space';el('[data-action="generate"]').click();
await wait(()=>el('#result code').textContent.split(' ').length===6);
assert(!el('#feedback').classList.contains('error'),'production passphrase succeeds');
el('#clear').click();assert(!el('#input').value&&!el('#lower').checked&&!!document.querySelector('.output-empty'),'Clear drops password inputs and output');
`)
}
