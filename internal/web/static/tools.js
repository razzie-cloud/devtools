import {visit, createScanner, format, applyEdits, printParseErrorCode} from './vendor/jsonc-parser/main.js';
import v4 from './vendor/uuid/v4.js';
import v7 from './vendor/uuid/v7.js';
import validateUUID from './vendor/uuid/validate.js';
import parseUUID from './vendor/uuid/parse.js';
import versionUUID from './vendor/uuid/version.js';
const enc = new TextEncoder();
const decoder = new TextDecoder('utf-8', {fatal:true});
export const bytes = text => enc.encode(text);
export function bounded(text, limit=1<<20) { if(bytes(text).length>limit) throw Error(`Input exceeds ${limit} bytes.`); return text; }
export function outputLimit(text) { if(bytes(text).length>4<<20) throw Error('Output exceeds 4 MiB.'); return text; }
export function hex(data) { return [...data].map(b=>b.toString(16).padStart(2,'0')).join(''); }
export function unhex(text) { if(!/^(?:[\da-f]{2})+$/i.test(text)) throw Error('Enter complete hexadecimal bytes.');return Uint8Array.from(text.match(/../g),s=>parseInt(s,16)); }
export function base64(data,url=false) { let binary='';for(let i=0;i<data.length;i+=8192) binary+=String.fromCharCode(...data.subarray(i,i+8192));let out=btoa(binary);return url?out.replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,''):out; }
export function unbase64(text,url=false) {
 const pattern=url?/^[A-Za-z0-9_-]*$/:/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/;
 if(!pattern.test(text)||text.length%4===1) throw Error('Malformed Base64 encoding.');
 const raw=url?text.replace(/-/g,'+').replace(/_/g,'/'):text;
 const result=Uint8Array.from(atob(raw),c=>c.charCodeAt(0));
 if(base64(result,url)!==text) throw Error('Noncanonical Base64 encoding.');
 return result;
}
export function jsonTool(text, action='format', indent='2 spaces') {
 bounded(text);const stack=[];const duplicates=[];
 visit(text,{
  onObjectBegin(){if(stack.length>=256)throw Error('JSON nesting exceeds 256 levels.');stack.push(new Set());},
  onArrayBegin(){if(stack.length>=256)throw Error('JSON nesting exceeds 256 levels.');stack.push(null);},
  onObjectEnd(){stack.pop();},onArrayEnd(){stack.pop();},
  onObjectProperty(name){const keys=stack.at(-1);if(keys.has(name)&&duplicates.length<20)duplicates.push(name);keys.add(name);},
  onError(code,offset){const prefix=text.slice(0,offset),line=prefix.split('\n').length,column=offset-prefix.lastIndexOf('\n');throw Error(`Line ${line}, column ${column}: ${printParseErrorCode(code)}.`);}
 },{allowTrailingComma:false,disallowComments:true,allowEmptyContent:false});
 let result=text;
 if(action==='format'){
  const edits=format(text,undefined,{tabSize:indent==='4 spaces'?4:2,insertSpaces:indent!=='Tabs',eol:'\n',keepLines:false});
  const size=bytes(text).length+edits.reduce((n,e)=>n+bytes(e.content).length-e.length,0);
  if(size>4<<20)throw Error('Output exceeds 4 MiB.');result=applyEdits(text,edits);
 }else if(action==='minify'){
  const scanner=createScanner(text,true);const parts=[];
  for(let token=scanner.scan();token!==17;token=scanner.scan())parts.push(text.slice(scanner.getTokenOffset(),scanner.getTokenOffset()+scanner.getTokenLength()));
  result=parts.join('');
 }else result='JSON is well-formed.';
 return {text:outputLimit(result),warning:duplicates.length?'Duplicate members preserved: '+duplicates.join(', '):''};
}
function readable(data) { try {const text=decoder.decode(data);try{return jsonTool(text).text;}catch{return text;}}catch{return 'Hex bytes: '+hex(data);} }
export function inspectToken(text,mode) {
 bounded(text); const parts=text.trim().split('.');const rows=[];let result='';let transfer;
 if(mode==='JWT'){
  if(parts.length===5){const header=JSON.parse(decoder.decode(unbase64(parts[0],true)));if(!header||typeof header.alg!=='string'||typeof header.enc!=='string'||!parts[2]||!parts[3]||!parts[4])throw Error('Malformed compact JWE.');parts.forEach(p=>unbase64(p,true));return {text:'Encrypted compact JWE. Its claims cannot be inspected without decryption.',warning:'Unverified'};}
  if(parts.length!==3||!parts[0]||!parts[1])throw Error('Expected three compact JWT/JWS segments.');
  const header=decoder.decode(unbase64(parts[0],true)),payload=decoder.decode(unbase64(parts[1],true));unbase64(parts[2],true);
  const h=JSON.parse(header),claims=JSON.parse(payload);
  if(!h||typeof h!=='object'||Array.isArray(h)||typeof h.alg!=='string'||!claims||typeof claims!=='object'||Array.isArray(claims))throw Error('Expected a JWT header and claims object.');
  if(h.alg!=='none'&&!parts[2])throw Error('Signed JWT has an empty signature.');
  if(h.b64===false)throw Error('Unencoded JWS payloads are not supported.');
  result='Header\n'+jsonTool(header).text+'\n\nClaims\n'+jsonTool(payload).text;
  rows.push(['alg',h.alg],['kid',h.kid??'(absent)']);
  for(const name of ['iss','sub','aud','jti']) if(name in claims) rows.push([name,typeof claims[name]==='string'?claims[name]:JSON.stringify(claims[name])]);
  for(const name of ['iat','nbf','exp'])if(name in claims){
   const n=claims[name];if(typeof n!=='number'||!Number.isFinite(n)||Math.abs(n*1000)>8640000000000000||!Number.isSafeInteger(Math.trunc(n*1000))){rows.push([name,'Cannot safely display this NumericDate. See raw claims.']);continue;}
   rows.push([name,new Date(n*1000).toISOString()+' · Unix seconds: '+n]);if(name==='exp'){transfer=String(n);rows.push(['Observed expiry',n*1000<=Date.now()?'In the past (unverified)':'In the future (unverified)']);}
  }
 }else{
  if(parts.length<3||parts.length>4||!/^v[1-4]$/.test(parts[0])||!['local','public'].includes(parts[1])||!parts[2]||parts.length===4&&!parts[3])throw Error('Malformed PASETO envelope.');
  const body=unbase64(parts[2],true),footer=parts[3]?unbase64(parts[3],true):null;
  rows.push(['Version',parts[0]],['Purpose',parts[1]]);
  if(parts[1]==='local'){
   const min={v1:80,v2:40,v3:80,v4:64}[parts[0]];if(body.length<min)throw Error('Encrypted PASETO body is too short.');
   result='Encrypted payload. Decryption is outside this tool.';
  }else if(parts[0]!=='v4'){result='Recognized envelope. Payload inspection for this version is unsupported.';}
  else{if(body.length<64)throw Error('PASETO v4.public body is shorter than its 64-byte signature.');result=readable(body.subarray(0,-64));rows.push(['Signature','64 bytes · not verified']);}
  if(footer)rows.push(['Footer (unverified)',readable(footer)]);
 }
 return {text:outputLimit(result),rows,warning:'Unverified. Signature validity, issuer trust and authorization are not checked.',transfer};
}
export function convertTime(text,mode,zone) {
 let ms;
 if(mode==='ISO 8601'){
  // Require a date/time and an explicit offset; never interpret an ambiguous local wall clock.
  const match=/^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,3}))?(Z|[+-]\d{2}:\d{2})$/.exec(text);
  if(!match)throw Error('Use ISO 8601 with seconds and Z or an explicit UTC offset.');
  const [,y,m,d,h,minute,s]=match.map((v,i)=>i>0&&i<7?Number(v):v);
  const days=new Date(Date.UTC(y===0?400:y,m,0)).getUTCDate();
  if(m<1||m>12||d<1||d>days||h>23||minute>59||s>59)throw Error('Invalid calendar date or time.');
  ms=Date.parse(text);if(!Number.isFinite(ms))throw Error('Date is outside the supported range.');
 }else{
  let value;
  if(mode==='Unix seconds'){
   const match=/^(-?)(\d+)(?:\.(\d{1,3}))?$/.exec(text);
   if(!match)throw Error('Enter Unix seconds with at most three decimal places.');
   value=(BigInt(match[2])*1000n+BigInt((match[3]||'').padEnd(3,'0')))*(match[1]?-1n:1n);
  }else{if(!/^-?\d+$/.test(text))throw Error('Enter integer Unix milliseconds.');value=BigInt(text);}
  if(value< -8640000000000000n||value>8640000000000000n)throw Error('Date is outside the supported range.');ms=Number(value);
 }
 const absolute=BigInt(ms<0?-ms:ms),remainder=absolute%1000n;const seconds=(ms<0?'-':'')+String(absolute/1000n)+(remainder?'.'+String(remainder).padStart(3,'0').replace(/0+$/,''):'');
 const date=new Date(ms);const rows=[['Unix seconds',seconds],['Unix milliseconds',String(ms)],['UTC',date.toISOString()]];
 const timeZone=zone==='Browser local'?Intl.DateTimeFormat().resolvedOptions().timeZone:zone;
 rows.push([timeZone,new Intl.DateTimeFormat('en-GB',{timeZone,dateStyle:'full',timeStyle:'long'}).format(date)]);
 return {text:rows.map(([k,v])=>k+': '+v).join('\n'),rows};
}
export function encodeText(text,mode,operation){
 if(mode==='URL component')return {text:operation==='Encode'?encodeURIComponent(text):decodeURIComponent(text)};
 if(operation==='Encode')return {text:base64(bytes(text),mode==='Base64URL')};
 return {text:decoder.decode(unbase64(text,mode==='Base64URL'))};
}
export function inspectUUID(text){
 if(!validateUUID(text))throw Error('Invalid UUID.');const version=versionUUID(text),data=parseUUID(text);const rows=[['Version',String(version)],['Variant',version===0?'Nil':version===15?'Max':'RFC 9562']];
 let ticks;
 if(version===7)rows.push(['Unix milliseconds',String(BigInt('0x'+hex(data.subarray(0,6))))],['Timestamp (UTC)',new Date(Number(BigInt('0x'+hex(data.subarray(0,6))))).toISOString()]);
 if(version===1)ticks=BigInt('0x'+(data[6]&15).toString(16)+hex(data.subarray(7,8))+hex(data.subarray(4,6))+hex(data.subarray(0,4)));
 if(version===6)ticks=BigInt('0x'+hex(data.subarray(0,6))+(data[6]&15).toString(16)+hex(data.subarray(7,8)));
 if(ticks!==undefined){const unix=ticks-122192928000000000n;rows.push(['Unix 100 ns ticks',String(unix)],['Timestamp (UTC)',new Date(Number(unix/10000n)).toISOString()]);}
 return {text:text.toLowerCase(),rows};
}
export function generateUUID(mode,count) { count=Number(count);if(![1,5,10].includes(count))throw Error('Unsupported UUID count.');return {text:Array.from({length:count},()=>mode==='UUID v7'?v7():v4()).join('\n')}; }
export function parseURL(text){const u=new URL(text);if(!['http:','https:'].includes(u.protocol))throw Error('Use an HTTP or HTTPS URL.');return u;}
export function randomString(length,alphabet){
 length=Number(length);if(!Number.isInteger(length)||length<1||length>4096)throw Error('Choose a length from 1 to 4096.');
 const chars=alphabet==='Hex'?'0123456789abcdef':alphabet==='URL-safe'?'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_':'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789';
 const limit=256-256%chars.length;let out='';while(out.length<length){const data=crypto.getRandomValues(new Uint8Array(256));for(const b of data){if(b<limit)out+=chars[b%chars.length];if(out.length===length)break;}}return {text:out};
}
export async function hashTool(text,mode,key,signature,length,alphabet){
 if(mode==='Secure random string')return randomString(length,alphabet);
 if(!crypto.subtle)throw Error('Web Crypto needs a secure browser context (HTTPS or localhost).');
 if(mode.startsWith('HMAC')){
  if(!key)throw Error('Enter an HMAC key.');const k=await crypto.subtle.importKey('raw',bytes(key),{name:'HMAC',hash:'SHA-256'},false,['sign','verify']);
  if(mode.endsWith('verify')){const sig=unhex(signature);if(sig.length!==32)throw Error('SHA-256 HMAC must contain 32 bytes.');const ok=await crypto.subtle.verify('HMAC',k,sig,bytes(text));return {text:ok?'HMAC matches.':'HMAC does not match.'};}
  return {text:hex(new Uint8Array(await crypto.subtle.sign('HMAC',k,bytes(text))))};
 }
 if(!['SHA-256','SHA-384','SHA-512'].includes(mode))throw Error('Unsupported hash.');return {text:hex(new Uint8Array(await crypto.subtle.digest(mode,bytes(text))))};
}
