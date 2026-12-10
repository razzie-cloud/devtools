package app

import "testing"

func TestToolChmod(t *testing.T) {
	testToolBrowser(t, "chmod", `
const convert=(input,mode='Octal')=>tool.run({input,mode});
const octal=input=>convert(input).text.split('\n')[0];
const symbolic=input=>convert(input).text.split('\n')[1];
assert(symbolic('755')==='rwxr-xr-x'&&octal('755')==='0755','ordinary octal mode');
assert(symbolic('644')==='rw-r--r--','ordinary non-executable mode');
assert(symbolic('0')==='---------'&&octal('0')==='0000','zero mode');
assert(symbolic('4755')==='rwsr-xr-x','setuid with execute');
assert(symbolic('4644')==='rwSr--r--','setuid without execute');
assert(symbolic('2750')==='rwxr-s---','setgid with execute');
assert(symbolic('2640')==='rw-r-S---','setgid without execute');
assert(symbolic('1777')==='rwxrwxrwt','sticky with execute');
assert(symbolic('1766')==='rwxrw-rwT','sticky without execute');
assert(symbolic('7000')==='--S--S--T'&&symbolic('7777')==='rwsrwsrwt','all special bits');
for(let mask=0;mask<=0o7777;mask++) {
 const source=mask.toString(8),result=convert(source);
 assert(convert(result.text.split('\n')[1],'Symbolic').mask===mask,'all 4096 symbolic roundtrips');
 const fields={mode:'Checkboxes'};
 const ids=['owner-read','owner-write','owner-execute','setuid','group-read','group-write','group-execute','setgid','other-read','other-write','other-execute','sticky'];
 const bits=[0o400,0o200,0o100,0o4000,0o40,0o20,0o10,0o2000,0o4,0o2,0o1,0o1000];
 ids.forEach((id,index)=>fields[id]=String(!!(mask&bits[index])));
 assert(tool.run(fields).mask===mask,'all 4096 checkbox roundtrips');
}
for(const [input,mode]of [['','Octal'],['888','Octal'],['10000','Octal'],['00000','Octal'],['-755','Octal'],['0o755','Octal'],['0755 file','Octal'],['x'.repeat(33),'Octal'],['rwxrwxrwx+','Symbolic'],['-rwxr-xr-x','Symbolic'],['rwxrwxrwS','Symbolic'],['rwxrwxrws','Symbolic'],['u=rwx,g=rx,o=rx','Symbolic'],['rwxr-x','Symbolic'],['0755','unknown']]) {
 let failed=false;try{convert(input,mode)}catch{failed=true}assert(failed,'invalid mode rejected '+input);
}
let failed=false;try{tool.run({mode:'Checkboxes','owner-read':true})}catch{failed=true}assert(failed,'checkbox values use explicit strings');
const special=convert('7000');assert(special.warning.includes('uppercase S/T')&&special.rows.find(row=>row[0]==='Sticky')[1].includes('directory'),'special-bit explanations');
el('#load-sample').click();await wait(()=>el('#input').value==='0755');el('[data-action="convert"]').click();
await wait(()=>el('#result').textContent.includes('rwxr-xr-x'));
assert(!el('#feedback').classList.contains('error'),'production worker');
assert(el('#owner-execute').checked&&!el('#group-write').checked,'parsed input updates checkboxes');
el('#mode').value='Symbolic';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(el('#input').value==='rwxr-xr-x','mode conversion preserves value');
el('#input').value='rwSr--r--';el('[data-action="convert"]').click();await wait(()=>el('#result').textContent.includes('4644'));
assert(el('#setuid').checked&&!el('#owner-execute').checked,'symbolic input updates special bits');
el('#mode').value='Checkboxes';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(!el('#permission-groups').hidden&&el('[data-field="input"]').hidden,'checkbox mode visibility');
el('#owner-execute').checked=true;el('[data-action="convert"]').click();await wait(()=>el('#result').textContent.includes('4744'));
assert(el('#result').textContent.includes('rwsr--r--'),'checkbox action');
for(const field of document.querySelectorAll('#permission-groups .field'))assert(field.firstElementChild.type==='checkbox'&&field.querySelector('label').htmlFor===field.querySelector('input').id,'aligned labeled checkbox');
el('#clear').click();assert(!el('#input').value&&[...document.querySelectorAll('#permission-groups input')].every(e=>!e.checked)&&!!document.querySelector('.output-empty'),'Clear removes all permission values');
el('[data-action="convert"]').click();await wait(()=>el('#result').textContent.includes('0000'));assert(el('#result').textContent.includes('---------'),'empty checkboxes are zero');
`)
}
