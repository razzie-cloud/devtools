import {bounded, outputLimit, jsonTool} from '../tools.js';
import {parseTree} from '../vendor/jsonc-parser/main.js';
import {parseDocument, stringify} from '../vendor/yaml/public-api.js';
import {isAlias, isMap, isScalar, isSeq} from '../vendor/yaml/nodes/identity.js';
import Papa from '../vendor/papaparse/papaparse.js';

export const sample = {mode:'YAML to JSON', delimiter:'Comma', shape:'Header objects', input:'service: devtools\nenabled: true\nports:\n  - 8080\n  - 8443\n'};
const yamlNote = 'YAML 1.2 only. Comments and numeric spelling are not retained. Anchors, aliases, explicit tags, merge keys and non-string keys are rejected. Numbers must round-trip without decimal precision loss.';
const csvNote = 'CSV cells become strings. Headers must be unique and nonempty; rows must have equal widths. JSON rows must be flat with consistent columns. Null becomes an empty cell, and JSON types are not retained. One final CSV newline is ignored.';

export function mount({root, node, t}) {
 const note = node('p', undefined, 'status-note');
 root.querySelector('.panel')?.append(note);
 const update = () => {
  const csv = root.querySelector('#mode').value.includes('CSV');
  note.textContent = t(csv ? csvNote : yamlNote);
  for (const id of ['delimiter','shape']) root.querySelector('#'+id).parentElement.hidden = !csv;
 };
 root.querySelector('#mode').addEventListener('change', update); update();
 return () => root.querySelector('#mode')?.removeEventListener('change', update);
}

// Compare decimal values before converting through Number, including exponent notation.
function decimalKey(source) {
 const match = /^([+-]?)(\d*)(?:\.(\d*))?(?:e([+-]?\d+))?$/i.exec(source);
 if (!match || !(match[2] || match[3]) || (match[4] || '').replace(/^[+-]/,'').length > 6) return null;
 let digits = (match[2] + (match[3] || '')).replace(/^0+/,'');
 if (!digits) return match[1] === '-' ? '-0' : '0';
 let exponent = Number(match[4] || 0) - (match[3] || '').length;
 const trailing = /0+$/.exec(digits)?.[0].length || 0;
 if (trailing) { digits = digits.slice(0,-trailing); exponent += trailing; }
 return (match[1] === '-' ? '-' : '') + digits + 'e' + exponent;
}
function safeNumber(value, source) {
 if (!Number.isFinite(value) || Number.isInteger(value) && !Number.isSafeInteger(value) || decimalKey(source) !== decimalKey(String(value))) {
  throw Error('A number would lose precision. Quote it as a string before converting.');
 }
 return value;
}
function jsonValue(source) {
 const validation = jsonTool(source, 'validate');
 if (validation.warning) throw Error('Duplicate JSON members cannot be converted safely.');
 const tree = parseTree(source);
 function check(node, depth) {
  if (depth > 64) throw Error('Conversion nesting exceeds 64 levels.');
  if (node.type === 'number') safeNumber(node.value, source.slice(node.offset,node.offset+node.length));
  for (const child of node.children || []) check(child,depth+(node.type === 'property' ? 0 : 1));
 }
 check(tree,0);
 return JSON.parse(source);
}
function yamlValue(source) {
 const doc = parseDocument(source, {version:'1.2', schema:'core', intAsBigInt:true, uniqueKeys:true, strict:true, merge:false});
 if (doc.errors.length || doc.warnings.length) throw Error('YAML syntax is invalid or uses an unsupported tag.');
 if (doc.directives.yaml.version !== '1.2') throw Error('Only YAML 1.2 documents are supported.');
 function read(node, depth) {
  if (depth > 64) throw Error('Conversion nesting exceeds 64 levels.');
  if (!node) return null;
  if (isAlias(node) || node.anchor || node.tag) throw Error('YAML anchors, aliases and explicit tags are not supported.');
  if (isSeq(node)) return node.items.map(item => read(item,depth+1));
  if (isMap(node)) {
   const value = Object.create(null);
   for (const pair of node.items) {
    const key = read(pair.key,depth+1);
    if (typeof key !== 'string' || key === '<<') throw Error('YAML mappings require string keys without merge keys.');
    if (Object.hasOwn(value,key)) throw Error('Duplicate YAML keys cannot be converted safely.');
    value[key] = read(pair.value,depth+1);
   }
   return value;
  }
  if (!isScalar(node)) throw Error('Unsupported YAML value.');
  const value = node.value;
  if (typeof value === 'bigint') {
   const n = Number(value);
   if (!Number.isSafeInteger(n) || /^-0+$/.test(node.source)) throw Error('A number would lose precision. Quote it as a string before converting.');
   return n;
  }
  return typeof value === 'number' ? safeNumber(value,node.source) : value;
 }
 return read(doc.contents,0);
}
function delimiterValue(name) {
 const delimiter = {Comma:',',Semicolon:';',Tab:'\t'}[name || 'Comma'];
 if (!delimiter) throw Error('Choose a supported CSV delimiter.');
 return delimiter;
}
function csvToJSON(source, delimiter, headers) {
 const parsed = Papa.parse(source, {delimiter, header:false, dynamicTyping:false, skipEmptyLines:false, worker:false});
 if (parsed.errors.length) throw Error('CSV syntax is invalid.');
 const rows = parsed.data;
 if (/[\r\n]$/.test(source) && rows.at(-1)?.length === 1 && rows.at(-1)[0] === '') rows.pop();
 if (!rows.length || !source) throw Error('Enter CSV data.');
 const width = rows[0].length;
 if (rows.length > (headers ? 10001 : 10000) || width > 1000) throw Error('CSV is limited to 10,000 data rows and 1,000 columns.');
 if (rows.some(row => row.length !== width)) throw Error('CSV rows must have equal widths.');
 if (!headers) return rows;
 const names = rows.shift();
 if (names.some(name => !name.trim()) || new Set(names).size !== names.length) throw Error('CSV headers must be unique and nonempty.');
 return rows.map(row => Object.fromEntries(names.map((name,i) => [name,row[i]])));
}
function jsonToCSV(value, delimiter, headers) {
 if (!Array.isArray(value) || !value.length) throw Error('JSON to CSV requires a nonempty array of rows.');
 if (value.length > 10000) throw Error('CSV is limited to 10,000 data rows and 1,000 columns.');
 let names, rows;
 if (headers) {
  if (value.some(row => !row || Array.isArray(row) || typeof row !== 'object')) throw Error('Header objects mode requires an array of flat objects.');
  names = Object.keys(value[0]);
  if (!names.length || names.some(name => !name.trim())) throw Error('CSV headers must be unique and nonempty.');
  if (value.some(row => Object.keys(row).length !== names.length || names.some(name => !Object.hasOwn(row,name)))) throw Error('JSON objects must have the same columns.');
  rows = value.map(row => names.map(name => row[name]));
 } else {
  if (value.some(row => !Array.isArray(row))) throw Error('Row arrays mode requires an array of arrays.');
  rows = value;
 }
 const width = rows[0].length;
 if (!width || width > 1000 || rows.some(row => row.length !== width)) throw Error('CSV rows must have equal widths and 1–1,000 columns.');
 if (rows.some(row => row.some(cell => cell !== null && typeof cell === 'object'))) throw Error('Nested objects and arrays cannot be converted to CSV.');
 return Papa.unparse(names ? [names,...rows] : rows, {delimiter, newline:'\r\n', header:false, quotes:true});
}
export function run(fields) {
 const source = bounded(fields.input || '');
 const headers = (fields.shape || 'Header objects') === 'Header objects';
 let text, warning;
 switch (fields.mode || 'YAML to JSON') {
  case 'YAML to JSON': text = JSON.stringify(yamlValue(source),null,2); warning = yamlNote; break;
  case 'JSON to YAML': text = stringify(jsonValue(source),{version:'1.2', aliasDuplicateObjects:false, lineWidth:0}); warning = yamlNote; break;
  case 'CSV to JSON': text = JSON.stringify(csvToJSON(source,delimiterValue(fields.delimiter),headers),null,2); warning = csvNote; break;
  case 'JSON to CSV': text = jsonToCSV(jsonValue(source),delimiterValue(fields.delimiter),headers); warning = csvNote; break;
  default: throw Error('Choose a supported conversion.');
 }
 return {text:outputLimit(text), warning};
}
