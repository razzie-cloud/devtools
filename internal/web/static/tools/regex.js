import {bounded, bytes, outputLimit} from '../tools.js';

export const sample = {
 mode: 'Match', pattern: '(?<user>[a-z]+)@(?<host>[a-z.]+)', flags: 'g',
 input: 'Contact ada@example.com or lin@example.org.', replacement: '$<user> at $<host>',
};
const note = 'JavaScript regular expressions only. Enter the pattern without / delimiters. Flags control first/global/sticky matching. Offsets use UTF-16 code units. Evaluation runs in a worker with a two-second deadline. Input: 256 KiB; pattern and replacement: 4 KiB; at most 1,000 matches and 64 captures. Reported values are limited to 256 characters.';
const replacementNote = 'Replacement uses JavaScript string syntax: $$, $&, $1–$99, $<name>, $` and $\'. Backslashes are literal; replacement code is never executed. Oversized output is rejected before replacement.';
const maximumMatches = 1000, maximumOutput = 4 << 20;

export function mount({root, node, t}) {
 const mode = root.querySelector('#mode'), help = node('p',t(note),'status-note');
 const replacementHelp = node('p',t(replacementNote),'status-note');
 root.querySelector('.panel').append(help,replacementHelp);
 const update = () => {
  const replace = mode.value === 'Replace';
  root.querySelector('[data-field="replacement"]').hidden = !replace;
  replacementHelp.hidden = !replace;
 };
 mode.addEventListener('change',update);update();
 return () => mode.removeEventListener('change',update);
}

// This is an upper bound only; native String.replace performs the substitutions.
function replacementBound(replacement, match, input) {
 let size = bytes(replacement).length;
 const tokens = /\$\$|\$&|\$`|\$'|\$(\d{1,2})|\$<([^>]*)>/g;
 for (const token of replacement.matchAll(tokens)) {
  let value = '';
  if (token[0] === '$&') value = match[0];
  else if (token[0] === '$`') value = input.slice(0,match.index);
  else if (token[0] === "$'") value = input.slice(match.index+match[0].length);
  else if (token[1]) {
   const number = Number(token[1]);
   // An unavailable two-digit capture can fall back to its first digit.
   const whole = bytes(match[number] || '').length, first = bytes(match[Number(token[1][0])] || '').length;
   size += Math.max(whole,first);
  } else if (token[2] !== undefined) value = match.groups?.[token[2]] || '';
  size += bytes(value).length;
 }
 return size;
}

export function run(fields, action = 'run') {
 if (typeof WorkerGlobalScope === 'undefined' || !(globalThis instanceof WorkerGlobalScope)) throw Error('Regex evaluation is available only in a worker.');
 if (action !== 'run') throw Error('Choose Run for regular expressions.');
 const input = bounded(fields.input || '',256 << 10);
 const pattern = bounded(fields.pattern || '',4096), flags = bounded(fields.flags || '',16);
 const replacement = bounded(fields.replacement || '',4096), mode = fields.mode || 'Match';
 if (!['Match','Replace'].includes(mode)) throw Error('Choose Match or Replace.');
 if (!/^[dgimsuvy]*$/.test(flags) || new Set(flags).size !== flags.length) throw Error('Use unique JavaScript flags: d, g, i, m, s, u, v or y.');
 let regex;
 try { regex = new RegExp(pattern,flags); }
 catch { throw Error('Invalid regular expression or unsupported flags.'); }
 const matches = regex.global ? input.matchAll(regex) : [regex.exec(input)].filter(Boolean);
 const report = [];
 let count = 0, end = 0, replacementSize = 0, reportSize = 0, truncated = false;
 const preview = value => value === undefined ? null : value.length > 256 ? {value:value.slice(0,256),truncated:true} : value;
 for (const match of matches) {
  if (++count > maximumMatches) {
   if (mode === 'Replace') throw Error('Replacement is limited to 1,000 matches. Narrow the pattern or remove g.');
   truncated = true; break;
  }
  if (match.length > 65) throw Error('Regex matching is limited to 64 capture groups.');
  if (mode === 'Replace') {
   replacementSize += bytes(input.slice(end,match.index)).length + replacementBound(replacement,match,input);
   end = match.index + match[0].length;
   if (replacementSize > maximumOutput) throw Error('Replacement may exceed 4 MiB. Reduce the input or replacement.');
  } else {
   const entry = {index:match.index,match:preview(match[0]),captures:match.slice(1).map(preview)};
   if (match.groups) entry.named = Object.fromEntries(Object.entries(match.groups).map(([name,value])=>[name,preview(value)]));
   if (match.indices) entry.indices = match.indices.map(range=>range || null);
   const size = bytes(JSON.stringify(entry)).length + 4;
   if (reportSize + size > 3 << 20) { truncated = true;break; }
   report.push(entry);reportSize += size;
  }
 }
 if (mode === 'Replace') {
  replacementSize += bytes(input.slice(end)).length;
  if (replacementSize > maximumOutput) throw Error('Replacement may exceed 4 MiB. Reduce the input or replacement.');
  regex.lastIndex = 0;
  return {text:outputLimit(input.replace(regex,replacement)),rows:[['Matches replaced',String(count)],['Offset units','UTF-16 code units']],warning:replacementNote};
 }
 return {
  text:report.length ? outputLimit(JSON.stringify(report,null,2)) : 'No matches.',
  rows:[['Matches shown',String(report.length)],['Offset units','UTF-16 code units']],
  warning:truncated ? 'Match report was truncated at its match or output limit. ' + note : note,
 };
}
