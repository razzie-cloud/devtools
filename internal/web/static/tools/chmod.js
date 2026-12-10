import {bounded} from '../tools.js';

const bits = [
 ['owner-read',0o400],['owner-write',0o200],['owner-execute',0o100],['setuid',0o4000],
 ['group-read',0o40],['group-write',0o20],['group-execute',0o10],['setgid',0o2000],
 ['other-read',0o4],['other-write',0o2],['other-execute',0o1],['sticky',0o1000],
];
const groups = [
 ['Owner', ['owner-read','owner-write','owner-execute','setuid']],
 ['Group', ['group-read','group-write','group-execute','setgid']],
 ['Others', ['other-read','other-write','other-execute','sticky']],
];
const note = 'Enter 1–4 octal digits or exactly nine symbolic permission characters (rwx, s/S and t/T). File-type characters, ACL suffixes and chmod expressions are not accepted. Inputs are limited to 32 bytes. No filesystem is changed.';
const warning = 'Lowercase s/t includes execute/search; uppercase S/T sets the special bit without execute/search. Effective access also depends on file type, ACLs, mount options and operating-system policy.';

export const sample = {
 mode:'Octal',input:'0755',
 'owner-read':'true','owner-write':'true','owner-execute':'true',setuid:'false',
 'group-read':'true','group-write':'false','group-execute':'true',setgid:'false',
 'other-read':'true','other-write':'false','other-execute':'true',sticky:'false',
};

function symbolic(mask) {
 let text = '';
 for(const [shift,special] of [[6,0o4000],[3,0o2000],[0,0o1000]]) {
  const value = mask >> shift & 7, specialSet = !!(mask & special);
  text += (value & 4 ? 'r' : '-') + (value & 2 ? 'w' : '-');
  let execute = value & 1 ? 'x' : '-';
  if(specialSet) {
   const letter = shift === 0 ? 't' : 's';
   execute = value & 1 ? letter : letter.toUpperCase();
  }
  text += execute;
 }
 return text;
}
function parse(source, mode) {
 const text = bounded(source,32).trim();
 if(mode === 'Octal') {
  if(!/^[0-7]{1,4}$/.test(text)) throw Error('Enter 1–4 octal digits from 0 to 7.');
  return parseInt(text,8);
 }
 if(mode !== 'Symbolic') throw Error('Choose Octal, Symbolic or Checkboxes.');
 if(!/^[r-][w-][xsS-][r-][w-][xsS-][r-][w-][xtT-]$/.test(text)) throw Error('Enter nine symbolic characters, such as rwxr-xr-x.');
 let mask = 0;
 for(const [offset,shift,special] of [[0,6,0o4000],[3,3,0o2000],[6,0,0o1000]]) {
  if(text[offset] === 'r') mask |= 4 << shift;
  if(text[offset+1] === 'w') mask |= 2 << shift;
  if(/[xst]/.test(text[offset+2])) mask |= 1 << shift;
  if(/[sStT]/.test(text[offset+2])) mask |= special;
 }
 return mask;
}
function checked(fields) {
 let mask = 0;
 for(const [id,bit] of bits) {
  if(fields[id] !== undefined && fields[id] !== 'true' && fields[id] !== 'false') throw Error('Permission checkbox values must be true or false.');
  if(fields[id] === 'true') mask |= bit;
 }
 return mask;
}
function updateCheckboxes(root,mask) { for(const [id,bit] of bits) root.querySelector('#'+id).checked = !!(mask & bit); }
function selected(root) { return checked(Object.fromEntries(bits.map(([id])=>[id,String(root.querySelector('#'+id).checked)]))); }

export function mount({root,node,t}) {
 const panel = root.querySelector('.panel'), mode = root.querySelector('#mode'), input = root.querySelector('#input');
 let grid = root.querySelector('#permission-groups');
 if(!grid) {
  grid = node('div',undefined,'record-grid');grid.id = 'permission-groups';
  for(const [label,ids] of groups) {
   const group = node('fieldset');group.append(node('legend',t(label)));
   for(const id of ids) {
    const field = root.querySelector('[data-field="'+id+'"]');
    const caption = id.endsWith('-read') ? 'Read' : id.endsWith('-write') ? 'Write' : id.endsWith('-execute') ? 'Execute / search' : id === 'setuid' ? 'Setuid' : id === 'setgid' ? 'Setgid' : 'Sticky';
    field.querySelector('label').textContent = t(caption);field.prepend(field.querySelector('input'));group.append(field);
   }
   grid.append(group);
  }
  panel.insertBefore(grid,panel.querySelector('.tool-actions'));
 }
 const help = node('p',t(note),'status-note');panel.append(help);
 let previous = mode.value;
 try { updateCheckboxes(root,parse(input.value,previous)); } catch {}
 const update = () => {
  const next = mode.value;
  let value;
  if(previous === 'Checkboxes') value = selected(root);
  else { try { value = parse(input.value,previous); } catch {} }
  if(value !== undefined) {
   updateCheckboxes(root,value);
   if(next !== 'Checkboxes') input.value = next === 'Symbolic' ? symbolic(value) : value.toString(8).padStart(4,'0');
  }
  grid.hidden = next !== 'Checkboxes';root.querySelector('[data-field="input"]').hidden = next === 'Checkboxes';
  previous = next;
 };
 mode.addEventListener('change',update);update();
 return () => {mode.removeEventListener('change',update);help.remove();};
}

export function run(fields, action = 'convert') {
 if(action !== 'convert') throw Error('Choose Convert for permissions.');
 const mode = fields.mode || 'Octal';
 const mask = mode === 'Checkboxes' ? checked(fields) : parse(fields.input || '',mode);
 const octal = mask.toString(8).padStart(4,'0'), text = symbolic(mask);
 const rights = shift => {
  const value = mask >> shift & 7;
  return [(value & 4) && 'read',(value & 2) && 'write',(value & 1) && 'execute / directory search'].filter(Boolean).join(', ') || 'none';
 };
 return {
  text:octal+'\n'+text, mask,
  rows:[['Octal',octal],['Symbolic',text],['Owner permissions',rights(6)],['Group permissions',rights(3)],['Others permissions',rights(0)],
   ['Setuid',mask & 0o4000 ? 'Set: executable files may run with the owner’s effective user ID.' : 'Not set'],
   ['Setgid',mask & 0o2000 ? 'Set: executable files may run with the group’s effective group ID; directories may pass their group to new entries.' : 'Not set'],
   ['Sticky',mask & 0o1000 ? 'Set: directory entry deletion/renaming is restricted to the entry owner, directory owner or privileged users.' : 'Not set']],
  warning,
 };
}

export function render(result,{extra}) {
 const root = extra.closest('#app');updateCheckboxes(root,result.mask);
 const mode = root.querySelector('#mode').value;
 root.querySelector('#input').value = mode === 'Symbolic' ? symbolic(result.mask) : result.mask.toString(8).padStart(4,'0');
}
