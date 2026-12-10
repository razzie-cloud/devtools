import {bounded, outputLimit, randomString} from '../tools.js';
import words from '../vendor/eff-wordlist/index.js';

export const sample = {mode:'Password', input:'20', lower:'true', upper:'true', digits:'true', symbols:'false', count:'1', words:'6', separator:'Space'};

const groups = {
 lower:'abcdefghijklmnopqrstuvwxyz', upper:'ABCDEFGHIJKLMNOPQRSTUVWXYZ', digits:'0123456789',
 symbols:'!"#$%&\'()*+,-./:;<=>?@[\\]^_`{|}~',
};
const note = 'Passwords use selected character groups without guaranteeing every group appears. Passphrases use the 7,776-word EFF list. Entropy describes this random generation process, not account security. Nothing is saved.';

export function mount({root, node, t}) {
 for(const id of ['lower','upper','digits']) root.querySelector('#'+id).checked = true;
 const mode = root.querySelector('#mode');
 const update = () => {
  const phrase = mode.value === 'Passphrase';
  for(const id of ['input','lower','upper','digits','symbols']) root.querySelector('[data-field="'+id+'"]').hidden = phrase;
  for(const id of ['words','separator']) root.querySelector('#'+id).parentElement.hidden = !phrase;
 };
 const help = node('p',t(note),'status-note');
 root.querySelector('.panel').append(help);
 mode.addEventListener('change', update); update();
 return () => {mode.removeEventListener('change', update); help.remove();};
}

function integer(source, fallback, min, max, message) {
 const text = bounded(source === undefined ? String(fallback) : source, 8);
 if(!/^[1-9]\d*$/.test(text)) throw Error(message);
 const value = Number(text);
 if(value < min || value > max) throw Error(message);
 return value;
}

function index(size) {
 const ceiling = 0x100000000 - 0x100000000 % size;
 const data = new Uint32Array(1);
 // Reject the incomplete final interval so every character/word has equal probability.
 do {crypto.getRandomValues(data);} while(data[0] >= ceiling);
 return data[0] % size;
}

export function run(fields, action = 'generate') {
 if(action !== 'generate') throw Error('Choose Generate for passwords.');
 if(typeof globalThis.crypto?.getRandomValues !== 'function') throw Error('Secure randomness is unavailable in this browser.');
 const count = integer(fields.count,1,1,20,'Choose a count from 1 to 20.');
 const mode = fields.mode || 'Password';
 let generate, entropy, unit;
 if(mode === 'Password') {
  const length = integer(fields.input,20,8,128,'Choose a password length from 8 to 128.');
  const ids = Object.keys(groups).filter(id => fields[id] === 'true');
  if(!ids.length) throw Error('Select at least one character group.');
  const alphabet = ids.map(id => groups[id]).join('');
  generate = ids.join(',') === 'lower,upper,digits'
   ? () => randomString(length,'Letters and digits').text
   : () => Array.from({length},() => alphabet[index(alphabet.length)]).join('');
  entropy = length * Math.log2(alphabet.length);
  unit = 'Characters per password';
  return {text:outputLimit(Array.from({length:count},generate).join('\n')),rows:[[unit,String(length)],['Alphabet size',String(alphabet.length)],['Generation entropy (bits)',entropy.toFixed(1)]],warning:note};
 }
 if(mode !== 'Passphrase') throw Error('Choose Password or Passphrase.');
 const length = integer(fields.words,6,4,12,'Choose a passphrase length from 4 to 12 words.');
 const separators = new Map([['Space',' '],['Underscore','_'],['Dot','.']]);
 const separator = separators.get(fields.separator || 'Space');
 if(separator === undefined) throw Error('Choose a supported word separator.');
 generate = () => Array.from({length},() => words[index(words.length)]).join(separator);
 entropy = length * Math.log2(words.length);
 return {text:outputLimit(Array.from({length:count},generate).join('\n')),rows:[['Words per passphrase',String(length)],['Wordlist','EFF Large Wordlist (7,776 words)'],['Generation entropy (bits)',entropy.toFixed(1)]],warning:note};
}
