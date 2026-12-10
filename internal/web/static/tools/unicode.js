import {bounded, bytes, hex, outputLimit} from '../tools.js';

export const sample = {input: 'Cafe\u0301\t👩‍💻\u00a0\u200b\n', normalization: 'NFC'};
const forms = ['NFC', 'NFD', 'NFKC', 'NFKD'];
const note = 'Input is limited to 64 KiB. Inspection shows the first 512 code points; counts cover the full input. Categories are not Unicode character names. Grapheme boundaries depend on the browser Unicode version. NFKC and NFKD may change meaning.';
const point = character => 'U+' + character.codePointAt(0).toString(16).toUpperCase().padStart(4, '0');
const escape = character => '\\u{' + character.codePointAt(0).toString(16).toUpperCase() + '}';
function preview(text) {
 const characters = [...text];
 const value = characters.slice(0, 120).join('');
 return JSON.stringify(value).replace(/[\p{Cf}\p{White_Space}]/gu, escape) + (characters.length > 120 ? '…' : '');
}
function category(character) {
 if (/\p{Cc}/u.test(character)) return 'Control';
 if (/\p{Cf}/u.test(character)) return 'Format / invisible';
 if (/\p{White_Space}/u.test(character)) return 'Whitespace';
 if (/\p{Mark}/u.test(character)) return 'Combining mark';
 return 'Other';
}
function details(text) {
 const lines = ['UTF-16 offset | Code point | UTF-8 bytes | Category | Character'];
 let offset = 0, count = 0;
 for (const character of text) {
  if (count < 512) {
   const type = category(character);
   const glyph = ['Control', 'Format / invisible', 'Whitespace'].includes(type) ? escape(character) : JSON.stringify(character);
   lines.push([offset, point(character), hex(bytes(character)).match(/../g).join(' '), type, glyph].join(' | '));
  }
  count++; offset += character.length;
 }
 return {text: lines.join('\n'), truncated: count > 512};
}

export function mount({root, node, t}) {
 const description = node('p', t(note), 'status-note');
 root.querySelector('.panel').append(description);
 return () => description.remove();
}

export function run(fields, action = 'inspect') {
 const input = bounded(fields.input || '', 64 << 10);
 if (!input.length) throw Error('Enter Unicode text to inspect.');
 if (!input.isWellFormed()) throw Error('Input contains an unpaired UTF-16 surrogate. UTF-8 inspection requires well-formed Unicode.');
 if (!['inspect', 'normalize'].includes(action)) throw Error('Choose Inspect or Normalize.');
 const form = fields.normalization || 'NFC';
 if (!forms.includes(form)) throw Error('Choose NFC, NFD, NFKC or NFKD.');
 if (typeof Intl.Segmenter !== 'function') throw Error('This browser does not support Unicode grapheme segmentation.');
 let points = 0, graphemes = 0;
 for (const ignored of input) points++;
 for (const ignored of new Intl.Segmenter('und', {granularity: 'grapheme'}).segment(input)) graphemes++;
 const rows = [
  ['UTF-16 code units', String(input.length)], ['Unicode code points', String(points)],
  ['Grapheme clusters', String(graphemes)], ['UTF-8 bytes', String(bytes(input).length)],
 ];
 for (const current of forms) {
  const normalized = input.normalize(current);
  rows.push([current, normalized === input ? 'Unchanged' : 'Changed: ' + preview(normalized)]);
 }
 if (action === 'normalize') {
  const normalized = outputLimit(input.normalize(form));
  rows.push(['Selected normalization', form], ['Normalized UTF-8 bytes', String(bytes(normalized).length)]);
  return {text: normalized, rows, warning: note};
 }
 const result = details(input);
 return {
  text: outputLimit(result.text), rows,
  warning: result.truncated ? 'Code point details were truncated to the first 512 code points. Counts cover the full input. ' + note : note,
 };
}
