import {loadMessages} from './messages.js';
import {hasExtension, loadExtension, needsDOM} from './extensions.js';
import {bounded, bytes, outputLimit, inspectToken, convertTime, inspectUUID, generateUUID, parseURL, hashTool} from './tools.js';
let generation=0,worker=null,workerTimer=null,controller=null,debounce=null,transfer=null,activeExtension=null,toolCleanup=null;
const knownTools=new Set([...document.querySelectorAll('a[href^="/tools/"]')].map(a=>a.getAttribute('href').split('/').at(-1)));
const $=s=>document.querySelector(s), value=id=>$('#'+id)?.value??'';
const expandedCategories=new Set();
let language={};
const t=text=>language[text]||text;
const storedKey='devtools:'+document.body.dataset.user;
function readPrefs(){try{const p=JSON.parse(localStorage.getItem(storedKey)||'{}');return {theme:['light','dark','system'].includes(p.theme)?p.theme:'system',favorites:Array.isArray(p.favorites)?p.favorites.filter(s=>knownTools.has(s)):[]};}catch{return {theme:'system',favorites:[]};}}
let prefs=readPrefs();
function savePrefs(){try{localStorage.setItem(storedKey,JSON.stringify(prefs));}catch{feedback(t('Preferences could not be saved in this browser.'));}}
const dark=matchMedia('(prefers-color-scheme: dark)');
function applyTheme(){document.documentElement.dataset.theme=prefs.theme==='system'?(dark.matches?'dark':'light'):prefs.theme;}
dark.addEventListener('change',applyTheme);applyTheme();
function feedback(message,error=false){const e=$('#feedback');if(e){e.textContent=message;e.classList.toggle('error',error);}}
function cancel(){generation++;clearTimeout(debounce);clearTimeout(workerTimer);debounce=null;workerTimer=null;worker?.terminate();worker=null;controller?.abort();controller=null;document.querySelectorAll('[data-action]').forEach(e=>{e.disabled=false;e.removeAttribute('aria-busy');});}
function erase(){cancel();document.querySelectorAll('#app textarea,#app input').forEach(e=>{if(e.type==='checkbox')e.checked=false;else{e.value='';e.removeAttribute('value');}});$('#extra')?.replaceChildren();const r=$('#result');if(r){delete r.copyText;r.replaceChildren();const empty=document.createElement('div');empty.className='output-empty';empty.textContent=t('Run the tool to see its output.');r.append(empty);}feedback('');}
function node(tag,text,className){const e=document.createElement(tag);if(text!==undefined)e.textContent=text;if(className)e.className=className;return e;}
function render(result){
 outputLimit([result.text||'',result.warning||'',...(result.rows||[]).flat().map(String)].join('\n'));const r=$('#result');if(!r)return;r.replaceChildren();$('#extra').replaceChildren();
 r.copyText=typeof result.text==='string'?result.text:null;
 if(typeof result.text==='string'){const pre=node('pre');pre.append(node('code',result.text));r.append(pre);}
 if(result.warning)r.append(node('p',t(result.warning),'status-note warning'));
 if(result.rows){const list=node('dl',undefined,'result-list');for(const [key,val]of result.rows){const row=node('div');row.append(node('dt',t(String(key))),node('dd',String(val)));list.append(row);}r.append(list);}
 activeExtension?.render?.(result,{extra:$('#extra'),node,t,feedback});
 feedback(t('Done.'));
}
function runWorker(data,epoch){
 worker=new Worker('/static/worker.js',{type:'module'});
 const fail=message=>{if(epoch!==generation)return;worker?.terminate();worker=null;clearTimeout(workerTimer);feedback(t(message),true);busy(false);};
 worker.onmessage=({data})=>{if(epoch!==generation)return;worker.terminate();worker=null;clearTimeout(workerTimer);busy(false);if(data.error)feedback(t(data.error),true);else{try{render(data.result);}catch(error){feedback(t(error.message),true);}}};
 worker.onerror=()=>fail('The tool could not complete this operation.');
 workerTimer=setTimeout(()=>fail('Operation exceeded two seconds. Reduce the input and try again.'),2000);
 worker.postMessage(data);
}
function busy(active){document.querySelectorAll('[data-action]').forEach(e=>{e.disabled=active;e.setAttribute('aria-busy',String(active));});}
function updateFields(){
 if($('#app')?.dataset.screen!=='hashes')return;
 const mode=value('mode');if(!mode.startsWith('HMAC')){$('#key').value='';$('#signature').value='';}if(mode==='Secure random string')$('#input').value='';for(const id of ['key','signature','length','alphabet']){
 const field=$('[data-field="'+id+'"]')||$('#'+id)?.parentElement;
 if(field)field.hidden=id==='key'?!mode.startsWith('HMAC'):id==='signature'?!mode.endsWith('verify'):mode!=='Secure random string';
 }
 const input=$('[data-field="input"]');if(input)input.hidden=mode==='Secure random string';
}
async function run(action){
 cancel();const epoch=generation,tool=$('#app').dataset.screen;
 try{
 if(hasExtension(tool)){
  const module=await loadExtension(tool);if(epoch!==generation)return;activeExtension=module;
  const fields={_language:$('#app').dataset.language,_messages:language};for(const e of document.querySelectorAll('#app .field input,#app .field textarea,#app .toolbar select'))fields[e.id]=bounded(e.type==='checkbox'?String(e.checked):e.value);
  busy(true);feedback(t('Working…'));
  if(needsDOM(tool)){const result=await module.run(fields,action);if(epoch===generation){render(result);busy(false);}}
  else runWorker({tool,fields,action},epoch);return;
 }
 const input=bounded(value('input')),right=bounded(value('right')),key=bounded(value('key'));bounded(value('signature'));
 if(tool==='json'||tool==='diff'){busy(true);feedback(t('Working…'));runWorker({tool,input,right,action,indent:value('indent')},epoch);return;}
 if(tool==='tokens'){
  const result=inspectToken(input,value('mode'));render(result);
  if(result.transfer){const b=node('button',t('Convert expiry time'));b.type='button';b.dataset.transfer=result.transfer;b.addEventListener('click',()=>{transfer={value:b.dataset.transfer,mode:'Unix seconds'};htmx.ajax('GET','/tools/time',{target:'#app',swap:'outerHTML'});});$('#extra').append(b);}return;
 }
 if(tool==='time')render(convertTime(input.trim(),value('mode'),value('zone')));

 else if(tool==='uuid')render(action==='generate'?generateUUID(value('mode'),value('count')):inspectUUID(input.trim()));
 else if(tool==='urls'){const u=parseURL(input.trim());render({text:u.href,warning:'URL normalization follows browser rules. Editing query parameters may change percent encoding and invalidate signed URLs.'});urlEditor(u);}
 else if(tool==='hashes'){const result=await hashTool(input,value('mode'),key,value('signature'),value('length'),value('alphabet'));if(epoch===generation)render(result);}
 else if(tool==='dns'){
  if(!input.trim())throw Error('Enter a DNS name or IP address.');
  const lookupController=new AbortController();controller=lookupController;const timeout=setTimeout(()=>lookupController.abort(),6000);busy(true);feedback(t('Looking up…'));
  try{
   const response=await fetch('/api/dns',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:input.trim(),type:value('record-type')}),signal:lookupController.signal,cache:'no-store',redirect:'error'});
   const result=await response.json();if(epoch!==generation)return;
   if(!response.ok)throw Error(result.error||'DNS lookup failed.');renderDNS(result);
  }finally{clearTimeout(timeout);if(epoch===generation)busy(false);}
 }
 }catch(error){if(epoch===generation){feedback(error.name==='AbortError'?t('Operation cancelled or timed out.'):t(error.message),true);busy(false);}}
}
function renderDNS(data){
 const statuses={0:'NOERROR',1:'FORMERR',2:'SERVFAIL',3:'NXDOMAIN',4:'NOTIMP',5:'REFUSED'};
 const rows=[['DNS status',statuses[data.Status]||String(data.Status)],['Resolver',data.resolver],...['RD','RA','AD','CD','TC'].map(k=>[k,String(data[k])])];
 const lines=[];for(const section of ['Answer','Authority']){lines.push(section);for(const r of data[section]||[])lines.push(`${r.name}  TTL ${r.TTL}  TYPE ${r.type}  ${r.data}`);}
 render({text:lines.join('\n'),rows,warning:data.truncated?'Response was truncated; only the first 100 records are shown.':data.Status===0&&!(data.Answer||[]).length?'NOERROR with no matching answer.':data.Status===3?'NXDOMAIN: this name does not exist in the resolver’s view.':''});
 $('#result').append(node('p',t('The AD flag is resolver-reported, not independent DNSSEC verification.'),'status-note'));
}
function urlEditor(url){
 const container=$('#extra'),fields=node('div',undefined,'url-fields');container.append(fields);
 const edit=(label,current,onchange)=>{const box=node('div'),id='url-'+fields.children.length,input=node('input');input.id=id;input.value=current;input.autocomplete='off';const lab=node('label',t(label));lab.htmlFor=id;box.append(lab,input);fields.append(box);input.addEventListener('input',()=>{try{onchange(input.value);$('#result code').textContent=url.href;feedback(t('URL updated.'));}catch{feedback(t('Invalid URL component.'),true);}});};
 for(const [label,prop]of [['Scheme','protocol'],['Host','hostname'],['Port','port'],['Path','pathname'],['Fragment','hash']])edit(label,url[prop],v=>{
 if(prop==='protocol'&&!/^https?:?$/.test(v))throw Error();
 if(prop==='hostname'){
  if(!v||/[@/?#]/.test(v))throw Error();const parsed=new URL(url.protocol+'//'+v+'/');
  if(parsed.port||parsed.username||parsed.password||parsed.hostname==='')throw Error();url.hostname=parsed.hostname;
 }else if(prop==='port'){
  if(v!==''&&(!/^\d+$/.test(v)||Number(v)>65535))throw Error();url.port=v;
 }else url[prop]=v;
});
 const query=node('div',undefined,'url-fields');fields.append(query);
 const entries=[...url.searchParams];if(entries.length>1000)throw Error('URL editor supports at most 1,000 query parameters.');const update=()=>{url.search='';for(const [k,v]of entries)url.searchParams.append(k,v);outputLimit(url.href);$('#result code').textContent=url.href;feedback(t('URL updated.'));};
 function redraw(){query.replaceChildren();entries.forEach((entry,index)=>{const row=node('div',undefined,'query-row');for(let i=0;i<2;i++){const wrap=node('div'),input=node('input'),id=`query-${index}-${i}`;input.value=entry[i];input.id=id;input.autocomplete='off';const lab=node('label',t(i?'Value':'Query key'));lab.htmlFor=id;wrap.append(lab,input);input.addEventListener('input',()=>{entry[i]=input.value;try{update();}catch(e){feedback(e.message,true);}});row.append(wrap);}const remove=node('button',t('Remove'));remove.type='button';remove.className='secondary outline';remove.addEventListener('click',()=>{entries.splice(index,1);update();redraw();});row.append(remove);query.append(row);});}
 redraw();const add=node('button',t('Add query parameter'));add.type='button';add.className='secondary outline';add.addEventListener('click',()=>{if(entries.length>=1000){feedback(t('URL editor supports at most 1,000 query parameters.'),true);return;}entries.push(['','']);redraw();query.lastElementChild?.querySelector('input')?.focus();});fields.append(add);
}
function filter(){
 const query=value('search').toLocaleLowerCase(),category=value('category'),only=$('#favorites-only')?.checked;
 document.querySelectorAll('.tool-card').forEach(card=>{card.hidden=!(card.textContent.toLocaleLowerCase().includes(query)&&(!category||card.dataset.category===category)&&(!only||prefs.favorites.includes(card.dataset.slug)));});
 if($('#no-results'))$('#no-results').hidden=!!$('.tool-card:not([hidden])');
}
async function init(){
 cancel();const epoch=generation;toolCleanup?.();toolCleanup=null;activeExtension=null;document.body.dataset.ready='false';const messages=await loadMessages($('#app').dataset.language);if(epoch!==generation)return;language=messages;if($('#main h1'))document.title=$('#main h1').textContent+' · Razzie Cloud';if($('#theme'))$('#theme').value=prefs.theme;updateFields();
 document.querySelectorAll('.favorite').forEach(b=>{const yes=prefs.favorites.includes(b.closest('.tool-card').dataset.slug);b.setAttribute('aria-pressed',String(yes));b.textContent=yes?'★':'☆';});
 if($('#favorites-only')&&location.hash==='#favorites')$('#favorites-only').checked=true;
 document.querySelectorAll('.tool-group').forEach(group=>{group.open=expandedCategories.has(group.dataset.category);});
 const nav=$('.tool-nav'),active=nav?.querySelector('[aria-current=page]'),group=active?.closest('.tool-group'),current=group?.open?active:group?.querySelector('summary');if(current&&nav.getClientRects().length){const item=current.getBoundingClientRect(),box=nav.getBoundingClientRect();if(item.top<box.top)nav.scrollTop-=box.top-item.top;else if(item.bottom>box.bottom)nav.scrollTop+=item.bottom-box.bottom;}
 if(transfer&&$('#app')?.dataset.screen==='time'){$('#input').value=transfer.value;$('#mode').value=transfer.mode;transfer=null;}
 const slug=$('#app')?.dataset.screen;if(hasExtension(slug)){try{const module=await loadExtension(slug);if(epoch!==generation)return;activeExtension=module;toolCleanup=module.mount?.({root:$('#app'),node,t,feedback})||null;}catch{if(epoch!==generation)return;feedback(t('The tool could not be loaded. Reload and try again.'),true);}}
 filter();document.body.dataset.ready='true';
}
const samples={json:'{"id":9007199254740993,"name":"Example","enabled":true}',tokens:'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJleGFtcGxlLXVzZXIiLCJleHAiOjE4OTM0NTYwMDB9.ZXhhbXBsZQ',time:'1796817600',urls:'https://example.com/search?tag=go&tag=web#results',uuid:'019b0348-0200-7000-8000-000000000001',diff:'service: devtools\ntimeout: 3s\nretries: 0',hashes:'abc',dns:'example.com'};
document.addEventListener('click',async event=>{
 const b=event.target.closest('button');if(!b)return;
 if(b.dataset.action){await run(b.dataset.action);return;}
 if(b.id==='clear'){erase();return;}
 if(b.id==='load-sample'){
  cancel();const epoch=generation,slug=$('#app').dataset.screen;
  if(hasExtension(slug)){try{const module=activeExtension||await loadExtension(slug);if(epoch!==generation)return;for(const [id,v]of Object.entries(module.sample||{})){const e=$('#'+id);if(e){if(e.type==='checkbox')e.checked=v==='true';else e.value=v;e.dispatchEvent(new Event('change',{bubbles:true}));}}}catch{if(epoch===generation)feedback(t('The sample could not be loaded.'),true);return;}}
  else{if($('#input'))$('#input').value=samples[slug]||'';if($('#right'))$('#right').value='service: devtools\ntimeout: 5s\nretries: 0';}
  feedback(t('Sample loaded.'));return;
 }
 if(b.id==='copy'){
  const r=$('#result');if(r.querySelector('.output-empty')){feedback(t('Run the tool before copying.'));return;}
  const epoch=generation;try{await navigator.clipboard.writeText(typeof r.copyText==='string'?r.copyText:r.textContent);if(epoch===generation)feedback(t('Output copied.'));}catch{if(epoch===generation)feedback(t('Copy failed. Select the output and copy it manually.'),true);}return;
 }
 if(b.classList.contains('favorite')){const slug=b.closest('.tool-card').dataset.slug,index=prefs.favorites.indexOf(slug);if(index>=0)prefs.favorites.splice(index,1);else prefs.favorites.push(slug);savePrefs();init();}
});
document.addEventListener('input',event=>{
 if(['search','category','favorites-only'].includes(event.target.id)){filter();return;}
 if(event.target.id==='theme'){prefs.theme=event.target.value;applyTheme();savePrefs();return;}
 if(event.target.id==='mode')updateFields();
 const tool=$('#app')?.dataset.screen;
 if(hasExtension(tool)&&event.target.closest('.field,.toolbar')){cancel();return;}
 if(!['json','tokens','diff'].includes(tool)||!['input','right','mode','indent','operation'].includes(event.target.id))return;
 cancel();if(!value('input')||bytes(value('input')).length>16384||tool==='diff')return;
 debounce=setTimeout(()=>run(tool==='json'?'format':'run'),350);
});
document.addEventListener('toggle',event=>{const group=event.target;if(!group.matches('.tool-group'))return;if(group.open)expandedCategories.add(group.dataset.category);else expandedCategories.delete(group.dataset.category);},true);
document.addEventListener('htmx:beforeRequest',event=>{if(event.detail.target?.id==='app'){erase();toolCleanup?.();toolCleanup=null;}});
document.addEventListener('htmx:beforeSwap',event=>{if(event.detail.target?.id==='app')cancel();});
document.addEventListener('htmx:afterSwap',event=>{if(event.detail.target?.id==='app'||event.target?.id==='app'){init();$('#main')?.focus();window.scrollTo(0,0);}});
document.addEventListener('htmx:historyRestore',init);
document.addEventListener('htmx:responseError',()=>{transfer=null;});
document.addEventListener('htmx:sendError',()=>{transfer=null;});
document.addEventListener('click',event=>{if(event.target.closest('[data-favorites-link]')){document.addEventListener('htmx:afterSwap',()=>{if($('#favorites-only')){$('#favorites-only').checked=true;filter();}},{once:true});}});
addEventListener('pagehide',()=>{erase();transfer=null;});addEventListener('pageshow',event=>{if(event.persisted){erase();transfer=null;}});
init();
