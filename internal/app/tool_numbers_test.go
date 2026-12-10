package app

import "testing"

func TestToolNumbers(t *testing.T) {
	testToolBrowser(t, "numbers", `
const base=(input,base='Decimal')=>tool.run({input,base,mode:'Base conversion'});
const bits=(input,interpretation='Unsigned',width='8',base='Decimal')=>tool.run({input,base,width,interpretation,mode:'Bit inspection'});
const sizes=(input,from='B',to='KiB')=>tool.run({input,'from-unit':from,'to-unit':to,mode:'Byte sizes'});
const row=(result,name)=>result.rows.find(r=>r[0]===name)?.[1];
assert(base('9007199254740993').text.includes('Hexadecimal: 0x20000000000001'),'exact integer beyond Number range');
assert(base('0x20000000000001','Hexadecimal').text.includes('Decimal: 9007199254740993'),'large hexadecimal exact');
assert(base('-0b101','Binary').text==='Binary: -0b101\nOctal: -0o5\nDecimal: -5\nHexadecimal: -0x5','signed base conversion');
assert(base('+077','Octal').text.includes('Decimal: 63'),'explicit octal and sign');
assert(base('0008','Decimal').text.includes('Decimal: 8'),'leading decimal zeros never imply octal');
assert(base('0').text==='Binary: 0b0\nOctal: 0o0\nDecimal: 0\nHexadecimal: 0x0','zero conversion');
assert(base('0beef','Hexadecimal').text.includes('Decimal: 48879'),'valid hexadecimal digits retain their selected base');
assert(base('0b10','Hexadecimal').text.includes('Decimal: 2832'),'hexadecimal 0b is not a binary prefix');
assert(base('0XFF','Hexadecimal').text.includes('Decimal: 255'),'matching case-insensitive prefix');
const min=bits('-128',"Signed two's complement");
assert(min.text==='10000000'&&row(min,'Unsigned decimal')==='128'&&row(min,'Interpreted decimal')==='-128','signed minimum');
const raw=bits('ff',"Signed two's complement",'8','Hexadecimal');
assert(row(raw,'Interpreted decimal')==='-1'&&row(raw,'Set bit count')==='8'&&row(raw,'Set bit positions (LSB = 0)')==='0, 1, 2, 3, 4, 5, 6, 7','raw signed bit pattern');
assert(row(bits('128'),'Interpreted decimal')==='128','unsigned interpretation');
assert(bits('256','Unsigned','16').text==='00000001 00000000','grouped width-padded bits');
assert(row(bits('0'),'Set bit positions (LSB = 0)')==='(none)','zero set bits');
const wide=bits('f'.repeat(64),"Signed two's complement",'256','Hexadecimal');
assert(row(wide,'Signed decimal')==='-1'&&row(wide,'Unsigned decimal')==='115792089237316195423570985008687907853269984665640564039457584007913129639935','exact 256-bit values');
assert(row(wide,'Set bit count')==='256','256-bit count');
assert(sizes('1','KiB','B').text==='1024 B','IEC kibi factor');
assert(sizes('1','MB','MiB').text==='0.95367431640625 MiB','SI to IEC exact decimal');
assert(sizes('1','MiB','MB').text==='1.048576 MB','IEC to SI exact decimal');
assert(sizes('1.5','KiB','B').text==='1536 B','fractional exact conversion');
assert(sizes('0.1').text==='0.00009765625 KiB','fractional bytes retained without rounding');
assert(sizes('9007199254740993','B','B').text==='9007199254740993 B','large byte value exact');
assert(sizes('1','EiB','B').text==='1152921504606846976 B','exbi factor');
assert(sizes('0').text==='0 KiB','zero bytes');
for(const [input,name]of [['','Decimal'],['1.5','Decimal'],['1e3','Decimal'],['NaN','Decimal'],['Infinity','Decimal'],['12','Binary'],['08','Octal'],['0xff','Decimal'],['0x','Hexadecimal'],['--1','Decimal'],['123','constructor'],['1'.repeat(4097),'Decimal']]){
 let failed=false;try{base(input,name)}catch{failed=true}assert(failed,'invalid or oversized base input rejected');
}
for(const fields of [{input:'256'},{input:'-1'},{input:'-129',interpretation:"Signed two's complement"},{input:'1',width:'0'},{input:'1',width:'7'},{input:'1',interpretation:'bad'}]){
 let failed=false;try{tool.run({mode:'Bit inspection',...fields})}catch{failed=true}assert(failed,'bit overflow and unsupported settings rejected');
}
for(const input of ['-1','+1','.5','1.','1e3','1 B','NaN','1'.repeat(257),'0.'+'1'.repeat(65)]){
 let failed=false;try{sizes(input)}catch{failed=true}assert(failed,'invalid byte amount rejected');
}
for(const unit of ['KB','kb','bits','constructor']){let failed=false;try{sizes('1',unit)}catch{failed=true}assert(failed,'explicit unit only');}
el('#load-sample').click();await wait(()=>el('#input').value==='9007199254740993');el('[data-action="convert"]').click();
await wait(()=>el('#result').textContent.includes('0x20000000000001'));
assert(!el('#feedback').classList.contains('error'),'production base action');
el('#mode').value='Bit inspection';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(!el('#width').parentElement.hidden&&el('#from-unit').parentElement.hidden,'bit controls only');
el('#input').value='ff';el('#base').value='Hexadecimal';el('#interpretation').value="Signed two's complement";el('[data-action="convert"]').click();
await wait(()=>el('#result').textContent.includes('Interpreted decimal')&&el('#result').textContent.includes('-1'));
el('#mode').value='Byte sizes';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(el('#base').parentElement.hidden&&!el('#from-unit').parentElement.hidden,'byte controls only');
el('#input').value='1.5';el('#from-unit').value='KiB';el('#to-unit').value='B';el('[data-action="convert"]').click();
await wait(()=>el('#result code').textContent==='1536 B');
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear removes number input and results');
`)
}
