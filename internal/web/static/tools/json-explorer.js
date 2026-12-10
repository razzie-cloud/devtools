import {bounded, jsonTool, outputLimit} from '../tools.js';
import {parseTree} from '../vendor/jsonc-parser/main.js';

export const sample = {
 mode: 'JSON Pointer',
 input: '{"users":[{"id":9007199254740993,"name":"Ada"}],"enabled":true}',
 pointer: '/users/0/id',
 right: '{"enabled":true,"users":[{"name":"Ada","id":9007199254740994}]}',
};
const pointerNote = 'Plain JSON Pointer syntax: ~0 means ~ and ~1 means /. Empty selects the root. Values retain their original JSON spelling. Each document is limited to 256 KiB and 128 levels.';
const compareNote = 'Object member order is ignored; array order matters. Numbers are compared by exact spelling, so 1 and 1.0 differ. Duplicate member names are rejected. At most 200 differences are shown, with value previews limited to 256 characters.';
const duplicateNote = 'Duplicate member names are preserved. Pointer lookup rejects duplicate names at a selected object.';

export function mount({root, node, t}) {
 const note = node('p', undefined, 'status-note');
 root.querySelector('.panel').append(note);
 const mode = root.querySelector('#mode');
 const update = () => {
  const compare = mode.value === 'Structural comparison';
  root.querySelector('[data-field="pointer"]').hidden = compare;
  root.querySelector('[data-field="right"]').hidden = !compare;
  note.textContent = t(compare ? compareNote : pointerNote);
 };
 mode.addEventListener('change', update); update();
 return () => mode.removeEventListener('change', update);
}

function document(source, rejectDuplicates = false) {
 bounded(source, 256 << 10);
 const validation = jsonTool(source, 'validate');
 if (rejectDuplicates && validation.warning) throw Error('Structural comparison requires unique decoded member names in both documents.');
 const tree = parseTree(source);
 let nodes = 0;
 function check(node, depth) {
  if (++nodes > 50000) throw Error('JSON explorer is limited to 50,000 syntax nodes per document.');
  if (depth > 128) throw Error('JSON explorer nesting exceeds 128 levels.');
  for (const child of node.children || []) check(child, depth + (node.type === 'property' ? 0 : 1));
 }
 check(tree, 0);
 return {source, tree, duplicates: !!validation.warning};
}
function raw(doc, node) { return doc.source.slice(node.offset, node.offset + node.length); }
function segments(pointer) {
 bounded(pointer, 4096);
 if (pointer === '') return [];
 if (!pointer.startsWith('/')) throw Error('Use an empty pointer or a pointer beginning with /. URI fragments are not supported.');
 const parts = pointer.slice(1).split('/');
 if (parts.length > 128) throw Error('JSON Pointer is limited to 128 segments.');
 return parts.map(part => {
  if (/~(?:[^01]|$)/.test(part)) throw Error('JSON Pointer escapes must be ~0 or ~1.');
  return part.replace(/~[01]/g, escape => escape === '~0' ? '~' : '/');
 });
}
function lookup(doc, pointer) {
 let current = doc.tree;
 for (const key of segments(pointer)) {
  if (current.type === 'object') {
   const matches = (current.children || []).filter(property => property.children[0].value === key);
   if (matches.length > 1) throw Error('JSON Pointer is ambiguous because the selected member name occurs more than once.');
   if (!matches.length) throw Error('JSON Pointer does not resolve to a value.');
   current = matches[0].children[1];
  } else if (current.type === 'array') {
   if (!/^(?:0|[1-9]\d*)$/.test(key)) throw Error('Array pointers require a zero-based integer without leading zeros; - does not select an existing element.');
   const index = Number(key);
   if (!Number.isSafeInteger(index) || index >= (current.children || []).length) throw Error('JSON Pointer array index is out of range.');
   current = current.children[index];
  } else throw Error('JSON Pointer cannot descend into a scalar value.');
 }
 return {text: outputLimit(raw(doc, current)), rows: [['Pointer', pointer || '(root)'], ['Value type', current.type]], warning: doc.duplicates ? duplicateNote : pointerNote};
}
function path(parent, key) { return parent + '/' + String(key).replace(/~/g, '~0').replace(/\//g, '~1'); }
function compare(left, right) {
 const differences = [];
 let truncated = false;
 function record(kind, pointer, a, b) {
  if (differences.length === 200) { truncated = true; return; }
  const preview = (doc, value) => {
   const text = raw(doc, value);
   return text.length > 256 ? text.slice(0, 256) + '…' : text;
  };
  const lines = [kind + ' ' + JSON.stringify(pointer)];
  if (a) lines.push('  Original: ' + preview(left, a));
  if (b) lines.push('  Compared: ' + preview(right, b));
  differences.push(lines.join('\n'));
 }
 function walk(a, b, pointer) {
  if (truncated) return;
  if (!a) { record('Added', pointer, a, b); return; }
  if (!b) { record('Removed', pointer, a, b); return; }
  if (a.type !== b.type) { record('Changed', pointer, a, b); return; }
  if (a.type === 'object') {
   const members = node => new Map((node.children || []).map(property => [property.children[0].value, property.children[1]]));
   const first = members(a), second = members(b);
   for (const [key, value] of first) { walk(value, second.get(key), path(pointer, key)); if (truncated) return; }
   for (const [key, value] of second) if (!first.has(key)) { walk(undefined, value, path(pointer, key)); if (truncated) return; }
  } else if (a.type === 'array') {
   const first = a.children || [], second = b.children || [];
   for (let i = 0; i < Math.max(first.length, second.length); i++) { walk(first[i], second[i], path(pointer, i)); if (truncated) return; }
  } else if (a.type === 'number' ? raw(left, a) !== raw(right, b) : a.value !== b.value) record('Changed', pointer, a, b);
 }
 walk(left.tree, right.tree, '');
 return {
  text: outputLimit(differences.length ? differences.join('\n\n') : 'No structural differences.'),
  rows: [['Differences shown', String(differences.length)]],
  warning: truncated ? 'Difference report was truncated to the first 200 differences. ' + compareNote : compareNote,
 };
}
export function run(fields, action = 'run') {
 if (action !== 'run') throw Error('Choose Run for JSON exploration.');
 if ((fields.mode || 'JSON Pointer') === 'JSON Pointer') return lookup(document(fields.input || ''), fields.pointer || '');
 if (fields.mode === 'Structural comparison') return compare(document(fields.input || '', true), document(fields.right || '', true));
 throw Error('Choose JSON Pointer or Structural comparison.');
}
