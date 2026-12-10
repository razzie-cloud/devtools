import {bounded, bytes, outputLimit} from '../tools.js';

// IANA HTTP Status Code Registry, snapshot 2026-12-08, checked 2026-12-10.
// https://www.iana.org/assignments/http-status-codes/
// Field semantics: RFC 9110 §§5,15; caching: RFC 9111 §5.2, RFCs 5861/8246.
// Native Headers and http-headers merge/normalize field lines; retain raw ordered lines here.
const statuses = `100|Continue|9110 §15.2.1
101|Switching Protocols|9110 §15.2.2
102|Processing|2518
103|Early Hints|8297
104|Upload Resumption Supported (temporary; expires 2027-11-13)|draft-ietf-httpbis-resumable-upload-05
200|OK|9110 §15.3.1
201|Created|9110 §15.3.2
202|Accepted|9110 §15.3.3
203|Non-Authoritative Information|9110 §15.3.4
204|No Content|9110 §15.3.5
205|Reset Content|9110 §15.3.6
206|Partial Content|9110 §15.3.7
207|Multi-Status|4918
208|Already Reported|5842
226|IM Used|3229
300|Multiple Choices|9110 §15.4.1
301|Moved Permanently|9110 §15.4.2
302|Found|9110 §15.4.3
303|See Other|9110 §15.4.4
304|Not Modified|9110 §15.4.5
305|Use Proxy (deprecated)|9110 §15.4.6
306|(Unused)|9110 §15.4.7
307|Temporary Redirect|9110 §15.4.8
308|Permanent Redirect|9110 §15.4.9
400|Bad Request|9110 §15.5.1
401|Unauthorized|9110 §15.5.2
402|Payment Required|9110 §15.5.3
403|Forbidden|9110 §15.5.4
404|Not Found|9110 §15.5.5
405|Method Not Allowed|9110 §15.5.6
406|Not Acceptable|9110 §15.5.7
407|Proxy Authentication Required|9110 §15.5.8
408|Request Timeout|9110 §15.5.9
409|Conflict|9110 §15.5.10
410|Gone|9110 §15.5.11
411|Length Required|9110 §15.5.12
412|Precondition Failed|9110 §15.5.13
413|Content Too Large|9110 §15.5.14
414|URI Too Long|9110 §15.5.15
415|Unsupported Media Type|9110 §15.5.16
416|Range Not Satisfiable|9110 §15.5.17
417|Expectation Failed|9110 §15.5.18
418|(Unused)|9110 §15.5.19
421|Misdirected Request|9110 §15.5.20
422|Unprocessable Content|9110 §15.5.21
423|Locked|4918
424|Failed Dependency|4918
425|Too Early|8470
426|Upgrade Required|9110 §15.5.22
428|Precondition Required|6585
429|Too Many Requests|6585
431|Request Header Fields Too Large|6585
451|Unavailable For Legal Reasons|7725
500|Internal Server Error|9110 §15.6.1
501|Not Implemented|9110 §15.6.2
502|Bad Gateway|9110 §15.6.3
503|Service Unavailable|9110 §15.6.4
504|Gateway Timeout|9110 §15.6.5
505|HTTP Version Not Supported|9110 §15.6.6
506|Variant Also Negotiates|2295
507|Insufficient Storage|4918
508|Loop Detected|5842
510|Not Extended (obsolete)|2774
511|Network Authentication Required|6585`.split('\n').map(line => line.split('|'));
const classes = ['Informational','Success','Redirection','Client error','Server error'];
const token = /^[!#$%&'*+.^_`|~\da-z-]+$/i;
const inspectionNote = 'Only pasted text is inspected; no request is sent. Field order, spelling and repeated lines are retained. HTTP/1-style fields and an optional start line are supported; body data, pseudo-fields and obsolete folding are rejected. Limits: 64 KiB, 200 fields and 8 KiB per line.';
const cacheNote = 'Cache directives are explained individually for the selected request/response context. Duplicates are retained; no winner or overall cacheability decision is inferred. Other response metadata, request headers and cache implementations also matter. References: RFC 9111, RFC 5861 and RFC 8246.';
const statusNote = 'IANA status registry snapshot: 2026-12-08. Temporary, unused and obsolete entries are labeled. Unassigned and nonstandard codes are not listed. Search by code, name, class or a class such as 4xx; leave empty to list all.';
export const sample = {mode:'Headers', context:'Response', input:'HTTP/1.1 200 OK\nContent-Type: application/json\nCache-Control: private, max-age=60, stale-while-revalidate=30\nSet-Cookie: session=example; Expires=Wed, 09 Dec 2026 12:00:00 GMT; HttpOnly\nSet-Cookie: theme=dark; Path=/\nETag: "example-v1"'};

export function mount({root, node, t}) {
 const note = node('p',undefined,'status-note'), mode = root.querySelector('#mode');
 root.querySelector('.panel').append(note);
 const update = () => {
  const status = mode.value === 'Status codes';
  root.querySelector('#context').parentElement.hidden = status;
  note.textContent = t(status ? statusNote : mode.value === 'Cache-Control' ? cacheNote : inspectionNote);
 };
 mode.addEventListener('change',update);update();
 return () => {mode.removeEventListener('change',update);note.remove();};
}
function statusSearch(input) {
 const query = bounded(input,256).trim().toLowerCase();
 const group = /^([1-5])xx$/.exec(query);
 const found = statuses.filter(([code,name,reference]) => group ? code[0] === group[1] : (code+' '+name+' '+reference+' '+classes[Number(code[0])-1]).toLowerCase().includes(query));
 return {text:outputLimit(found.length ? found.map(([code,name,reference]) => `${code} ${name}\n  ${classes[Number(code[0])-1]} · ${reference.startsWith('draft-') ? reference : 'RFC '+reference}`).join('\n\n') : 'No registered status matches.'),rows:[['Matching statuses',String(found.length)]],warning:statusNote};
}
function cleanInput(source) {
 const input = bounded(source,64 << 10);
 if (/[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]/.test(input) || /\r(?!\n)/.test(input)) throw Error('Headers contain a control character or a bare carriage return.');
 return input.replace(/\r\n/g,'\n');
}
function headers(source) {
 const input = cleanInput(source), fields = [], lines = input.split('\n');
 let start = '', ended = false;
 for (const [index,line] of lines.entries()) {
  bounded(line,8192);
  if (!line) { ended = true; continue; }
  if (ended) throw Error('Paste one header block without body data or blank lines between fields.');
  if (/^[ \t]/.test(line)) throw Error('Obsolete folded header lines are not supported. Put each field on its own line.');
  if (index === 0 && (/^HTTP\/(?:1\.[01]|2|3)[ \t]+[1-5]\d{2}(?:[ \t]+.*)?$/.test(line) || /^[!#$%&'*+.^_`|~\da-z-]+[ \t]+\S+[ \t]+HTTP\/(?:1\.[01]|2|3)$/i.test(line))) {start = line; continue;}
  const match = /^([^:]+):(.*)$/.exec(line);
  if (!match || !token.test(match[1])) throw Error('Use name: value header lines. HTTP/2 and HTTP/3 pseudo-fields are unsupported.');
  fields.push({name:match[1], value:match[2].replace(/^[ \t]+|[ \t]+$/g,''), raw:line, key:match[1].toLowerCase()});
  if (fields.length > 200) throw Error('Header inspection is limited to 200 fields.');
 }
 if (!fields.length && !start) throw Error('Enter HTTP headers to inspect.');
 return {fields,start};
}
function cacheTokens(source) {
 const input = cleanInput(source), parts = [];
 let start = 0, quoted = false, escaped = false;
 for (let i=0;i<=input.length;i++) {
  const character = input[i];
  if (character === '\n') throw Error('Cache-Control values cannot contain line breaks.');
  if (escaped) {escaped=false;continue;}
  if (quoted && character === '\\') {escaped=true;continue;}
  if (character === '"') quoted=!quoted;
  if (i===input.length || character===',' && !quoted) {
   const part=input.slice(start,i).trim();start=i+1;
   if (part) parts.push(part);
   if (parts.length > 128) throw Error('Cache-Control is limited to 128 directives.');
  }
 }
 if (quoted || escaped) throw Error('Cache-Control contains an unterminated quoted value.');
 if (!parts.length) throw Error('Enter Cache-Control directives to explain.');
 return parts.map(raw => {
  const equals=raw.indexOf('='), name=(equals<0 ? raw : raw.slice(0,equals)).trim(), argument=equals<0 ? undefined : raw.slice(equals+1).trim();
  if (!token.test(name) || argument!==undefined && !token.test(argument) && !/^"(?:[^"\\]|\\[\s\S])*"$/.test(argument)) throw Error('Malformed Cache-Control directive. Use a token or a quoted value.');
  return {raw,name:name.toLowerCase(),quoted:argument?.startsWith('"') || false,value:argument?.startsWith('"') ? argument.slice(1,-1).replace(/\\([\s\S])/g,'$1') : argument};
 });
}
const common = {
 'max-age': ['both','seconds','Sets response freshness lifetime, or the maximum acceptable response age in a request. Existing age still counts.'],
 'no-cache': ['both','fields','Requires validation before reusing a stored response; it does not prohibit storage. A qualified response form applies to its named fields.'],
 'no-store': ['both','flag','Forbids storage of the affected request/response in HTTP caches.'],
 'no-transform': ['both','flag','Asks intermediaries to preserve the representation without transformations.'],
 'max-stale': ['Request','optional-seconds','A request accepts stale responses up to this many seconds past freshness; no value accepts any staleness allowed by other rules.'],
 'min-fresh': ['Request','seconds','A request requires at least this many seconds of remaining freshness.'],
 'only-if-cached': ['Request','flag','A request asks for a stored response; a cache returns 504 if it cannot satisfy the request without forwarding it.'],
 'must-revalidate': ['Response','flag','A stale response must be successfully validated before reuse, including when a cache is disconnected.'],
 'proxy-revalidate': ['Response','flag','Applies stale-response validation requirements to shared caches.'],
 'must-understand': ['Response','flag','Limits storage to caches that understand the status code and its caching requirements.'],
 'private': ['Response','fields','An unqualified response is for private caches only. A qualified form restricts shared storage of its named fields.'],
 'public': ['Response','flag','Explicitly permits shared-cache storage in cases otherwise restricted, subject to the other caching requirements.'],
 's-maxage': ['Response','seconds','Sets shared-cache freshness lifetime, overriding max-age and Expires there, and implies proxy-revalidate.'],
 'immutable': ['Response','flag','A fresh response is not expected to change, so clients can skip validation while it remains fresh. Freshness is not extended.'],
 'stale-while-revalidate': ['Response','seconds','Allows stale reuse for the stated interval while the cache revalidates in the background.'],
 'stale-if-error': ['both','seconds','Allows stale reuse for the stated interval after certain server or network errors.'],
};
function explain(values, context) {
 if (!['Request','Response'].includes(context)) throw Error('Choose Request or Response header context.');
 const directives=cacheTokens(values.join(',')), counts=new Map(), lines=[];
 for (const entry of directives) counts.set(entry.name,(counts.get(entry.name)||0)+1);
 for (const entry of directives) {
  const meaning=Object.hasOwn(common,entry.name) ? common[entry.name] : null;
  const notes=[];
  if (meaning) {
   if (meaning[0]!=='both' && meaning[0]!==context) notes.push('Not defined for this context; no behavior assumed.');
   const shape=meaning[1];
   if (shape==='flag' && entry.value!==undefined || shape==='seconds' && !/^\d+$/.test(entry.value || '') || shape==='optional-seconds' && entry.value!==undefined && !/^\d+$/.test(entry.value) || shape==='fields' && entry.value!==undefined && (!entry.quoted || context==='Request' || entry.value.split(',').some(name=>!token.test(name.trim())))) notes.push('Invalid argument for this directive.');
   notes.unshift(meaning[2]);
  } else notes.push('Unknown extension directive; no behavior assumed.');
  if (counts.get(entry.name)>1) notes.push('Repeated directive; values are not combined or selected.');
  lines.push(entry.raw+'\n  '+notes.join('\n  '));
 }
 return lines.join('\n\n');
}
function inspectHeaders(input,context) {
 const parsed=headers(input), repeated=new Map();
 for (const field of parsed.fields) repeated.set(field.key,(repeated.get(field.key)||0)+1);
 const counts=[...repeated].filter(([,count])=>count>1).map(([name,count])=>name+' ×'+count);
 const cache=parsed.fields.filter(field=>field.key==='cache-control').map(field=>field.value);
 let text=[parsed.start,...parsed.fields.map(field=>field.raw)].filter(Boolean).join('\n');
 if(cache.length) text+='\n\nCache-Control ('+context+')\n'+explain(cache,context);
 return {text:outputLimit(text),rows:[['Fields',String(parsed.fields.length)],['Distinct field names',String(repeated.size)],['Repeated field names',counts.join(', ')||'(none)']],warning:inspectionNote+(cache.length ? ' '+cacheNote : '')};
}
export function run(fields, action='run') {
 if(action!=='run') throw Error('Choose Run for HTTP reference.');
 const input=bounded(fields.input || '',64 << 10), mode=fields.mode || 'Headers', context=fields.context || 'Response';
 if(!['Request','Response'].includes(context)) throw Error('Choose Request or Response header context.');
 if(mode==='Status codes') return statusSearch(input);
 if(mode==='Headers') return inspectHeaders(input,context);
 if(mode==='Cache-Control') {
  const source=cleanInput(input), prefixed=/^[ \t]*cache-control:/i.test(source);
  const values=prefixed ? headers(source).fields.map(field=>{if(field.key!=='cache-control')throw Error('Paste Cache-Control values or Cache-Control field lines only.');return field.value;}) : [source];
  return {text:outputLimit(explain(values,context)),rows:[['Header context',context]],warning:cacheNote};
 }
 throw Error('Choose Headers, Status codes or Cache-Control.');
}
