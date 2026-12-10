import {bounded, bytes, outputLimit} from '../tools.js';

export const sample = {input: 'Banana\napple\nBanana\n\nÁrvíz\n', mode: 'Sort ascending', comparison: 'Case sensitive', blanks: 'Keep empty lines'};
const lineModes = ['Sort ascending', 'Sort descending', 'Deduplicate lines'];
const identifierModes = ['snake_case', 'kebab-case', 'camelCase', 'PascalCase'];
const analysisNote = 'Limits: 256 KiB and 20,000 lines. Counts distinguish UTF-16 code units, Unicode code points and UTF-8 bytes, not grapheme clusters. CRLF counts as one separator. A final separator ends the last line; empty input has zero lines.';
const lineNote = 'Lines are never trimmed. Empty means zero characters; whitespace-only lines remain. Sorting uses stable UTF-16 lexical order. Ignore case compares Unicode lowercase keys and retains original spelling; deduplication keeps the first occurrence. Uniform LF, CRLF or CR and the final separator are preserved; mixed separators are rejected.';
const identifierNote = 'Identifier case converts each line independently. Camel/acronym boundaries and non-letter/number separators split words; combining marks stay with letters. Words are lowercased before joining, and separators are discarded. Uniform line endings and the final separator are preserved. Case conversion uses default Unicode rules, without locale-specific casing.';
const caseNote = 'Uppercase and lowercase use default Unicode rules, without locale-specific casing. Whitespace, punctuation and line endings are preserved. Letter case conversion can change text length.';

export function mount({root, node, t}) {
 const mode = root.querySelector('#mode'), help = node('p',t(analysisNote),'status-note'), details = node('p',undefined,'status-note');
 root.querySelector('.panel').append(help,details);
 const update = () => {
  const lines = lineModes.includes(mode.value);
  for(const id of ['comparison','blanks']) root.querySelector('#'+id).parentElement.hidden = !lines;
  details.hidden = mode.value === 'Analyze';
  details.textContent = t(lines ? lineNote : identifierModes.includes(mode.value) ? identifierNote : caseNote);
 };
 mode.addEventListener('change',update);update();
 return () => {mode.removeEventListener('change',update);help.remove();details.remove();};
}

function split(input) {
 const endings = input.match(/\r\n|\r|\n/g) || [];
 const separator = endings[0] || '\n';
 const finalSeparator = /(?:\r\n|\r|\n)$/.exec(input)?.[0] || '';
 const final = !!finalSeparator;
 const lines = input ? input.split(/\r\n|\r|\n/) : [];
 if(final) lines.pop();
 if(lines.length > 20000) throw Error('Text utilities are limited to 20,000 lines.');
 return {lines, separator, final, finalSeparator, mixed: new Set(endings).size > 1};
}
function join(lines, source) {
 return lines.join(source.separator) + (lines.length && source.final ? source.separator : '');
}
function identifier(line, mode) {
 const words = (line.replace(/([\p{Ll}\p{N}]\p{M}*)(\p{Lu})/gu,'$1 $2')
  .replace(/(\p{Lu}\p{M}*)(\p{Lu}\p{M}*\p{Ll})/gu,'$1 $2')
  .match(/[\p{L}\p{N}][\p{L}\p{M}\p{N}]*/gu) || []).map(word => word.toLowerCase());
 const capital = word => word.replace(/^./u,character => character.toUpperCase());
 if(mode === 'snake_case') return words.join('_');
 if(mode === 'kebab-case') return words.join('-');
 return words.map((word,index) => mode === 'PascalCase' || index ? capital(word) : word).join('');
}

export function run(fields, action = 'run') {
 if(action !== 'run') throw Error('Choose Run for text utilities.');
 const input = bounded(fields.input || '',256 << 10);
 if(!input.isWellFormed()) throw Error('Text contains an unpaired UTF-16 surrogate. Use well-formed Unicode for accurate byte counts.');
 const source = split(input), mode = fields.mode || 'Analyze';
 let text = input, warning = analysisNote;
 if(lineModes.includes(mode)) {
  if(source.mixed) throw Error('Line transforms require uniform LF, CRLF or CR separators. Mixed line endings are not normalized automatically.');
  const comparison = fields.comparison || 'Case sensitive', blanks = fields.blanks || 'Keep empty lines';
  if(!['Case sensitive','Ignore case'].includes(comparison)) throw Error('Choose Case sensitive or Ignore case.');
  if(!['Keep empty lines','Remove empty lines'].includes(blanks)) throw Error('Choose whether to keep or remove empty lines.');
  let lines = blanks === 'Remove empty lines' ? source.lines.filter(line => line !== '') : [...source.lines];
  const key = line => comparison === 'Ignore case' ? line.toLowerCase() : line;
  if(mode === 'Deduplicate lines') {
   const seen = new Set();
   lines = lines.filter(line => {const value=key(line);if(seen.has(value)) return false;seen.add(value);return true;});
  } else {
   const entries = lines.map(value => ({value,key:key(value)}));
   entries.sort((a,b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0) * (mode === 'Sort descending' ? -1 : 1));
   lines = entries.map(entry => entry.value);
  }
  text = join(lines,source);warning = lineNote;
 } else if(mode === 'Uppercase' || mode === 'Lowercase') {
  text = mode === 'Uppercase' ? input.toUpperCase() : input.toLowerCase();warning = caseNote;
 } else if(identifierModes.includes(mode)) {
  if(source.mixed) throw Error('Line transforms require uniform LF, CRLF or CR separators. Mixed line endings are not normalized automatically.');
  text = join(source.lines.map(line => identifier(line,mode)),source);warning = identifierNote;
 } else if(mode !== 'Analyze') throw Error('Choose a supported text operation.');
 let points = 0;
 for(const character of input) points++;
 const rows = [
  ['UTF-16 code units',String(input.length)], ['Unicode code points',String(points)], ['UTF-8 bytes',String(bytes(input).length)],
  ['Lines',String(source.lines.length)], ['Empty lines',String(source.lines.filter(line => line === '').length)],
  ['Whitespace-only lines',String(source.lines.filter(line => line !== '' && /^\s+$/u.test(line)).length)],
  ['Final line separator',source.final ? source.finalSeparator === '\r\n' ? 'CRLF' : source.finalSeparator === '\r' ? 'CR' : 'LF' : 'None'],
 ];
 if(mode !== 'Analyze') rows.push(['Output UTF-8 bytes',String(bytes(text).length)],['Output lines',String(split(text).lines.length)]);
 return {text:outputLimit(text),rows,warning};
}
