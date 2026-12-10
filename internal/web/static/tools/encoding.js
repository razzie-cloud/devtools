import {bounded, bytes, encodeText, hex, unhex, outputLimit} from '../tools.js';
import {decodeHTML} from '../vendor/entities/decode.js';
import {escapeUTF8} from '../vendor/entities/escape.js';

export const sample = {mode:'Base64', operation:'Encode', input:'Hello, world!'};
const htmlNote = 'HTML encoding escapes &, <, >, quotes and apostrophes. Decoding follows HTML text-reference rules: unknown names remain literal, some references omit semicolons, and invalid numeric references use HTML replacements. Markup is always text; nothing is rendered or fetched.';
const hexNote = 'Encode converts UTF-8 text to hexadecimal bytes. Decode accepts complete byte pairs, optionally separated by ASCII spaces, tabs or newlines; 0x prefixes are unsupported. Invalid UTF-8 is rejected, and a UTF-8 byte-order mark is preserved.';

export function mount({root, node, t}) {
 const mode=root.querySelector('#mode'),note=node('p',undefined,'status-note');
 root.querySelector('.panel').append(note);
 const update=()=>{
  note.hidden=!['HTML entities','Hex / UTF-8'].includes(mode.value);
  note.textContent=t(mode.value==='HTML entities'?htmlNote:hexNote);
 };
 mode.addEventListener('change',update);update();
 return ()=>{mode.removeEventListener('change',update);note.remove();};
}

export function run(fields, action='run') {
 if(action!=='run') throw Error('Choose Run for encoding.');
 const input=bounded(fields.input || ''),mode=fields.mode || 'Base64',operation=fields.operation || 'Encode';
 if(!['Encode','Decode'].includes(operation)) throw Error('Choose Encode or Decode.');
 if(['Base64','Base64URL','URL component'].includes(mode)) return {text:outputLimit(encodeText(input,mode,operation).text)};
 if(!['HTML entities','Hex / UTF-8'].includes(mode)) throw Error('Choose a supported encoding.');
 if(!input.isWellFormed()) throw Error('Input contains an unpaired UTF-16 surrogate. Use well-formed Unicode text.');
 if(mode==='HTML entities') return {text:outputLimit(operation==='Encode'?escapeUTF8(input):decodeHTML(input)),warning:htmlNote};
 if(operation==='Encode') return {text:outputLimit(hex(bytes(input))),warning:hexNote};
 const source=input.replace(/^[ \t\r\n]+|[ \t\r\n]+$/g,'');
 let data;
 if(!source) data=new Uint8Array();
 else {
  const groups=source.split(/[ \t\r\n]+/);
  if(groups.some(group=>!/^(?:[\da-f]{2})+$/i.test(group))) throw Error('Enter complete hexadecimal byte pairs with optional ASCII whitespace between groups.');
  data=unhex(groups.join(''));
 }
 let text;
 try {text=new TextDecoder('utf-8',{fatal:true,ignoreBOM:true}).decode(data);}
 catch {throw Error('Hex bytes are not valid UTF-8.');}
 return {text:outputLimit(text),warning:hexNote};
}
