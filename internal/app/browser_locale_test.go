package app

import "testing"

func TestBrowserCatalogLoading(t *testing.T) {
	testToolBrowser(t, "colors", `
 const {loadMessages}=await import('/static/messages.js');
 assert(!el('#app').hasAttribute('data-messages'),'server catalog is not embedded in HTML');
 const hu=await loadMessages('hu');
 assert(hu['Foreground']==='Előtér','independent Hungarian browser catalog');
 assert(!hu['Signed-in account'],'backend-only copy stays out of browser catalog');
 assert(Object.keys(await loadMessages('en')).length===0,'English uses source text');
 const original=window.fetch, paths=[];
 try {
  window.fetch=async path=>{paths.push(path);return new Response(JSON.stringify({'Foreground':'Premier plan'}),{status:200})};
  const third=await loadMessages('fr-CA');
  assert(third['Foreground']==='Premier plan'&&paths[0]==='/static/fr-CA.json','third language uses its own filename');
  await loadMessages('fr-CA');assert(paths.length===1,'loaded catalogs are cached');
  window.fetch=async()=>new Response('',{status:503});
  assert(Object.keys(await loadMessages('de')).length===0,'HTTP failure falls back to source text');
  window.fetch=async()=>new Response(JSON.stringify({'Foreground':'Vordergrund'}),{status:200});
  assert((await loadMessages('de'))['Foreground']==='Vordergrund','failed downloads can be retried');
  for(const payload of ['{','null','[]','{"Foreground":7}','{"Foreground":""}']) {
   window.fetch=async()=>new Response(payload,{status:200});
   assert(Object.keys(await loadMessages('invalid-'+payload.length)).length===0,'invalid catalogs fall back');
  }
  window.fetch=async()=>{throw new TypeError('offline')};
  assert(Object.keys(await loadMessages('it')).length===0,'network failure falls back');
  // Exercise an actual app swap using a language with no backend catalog in this fixture.
  window.fetch=async (path,options)=>path==='/static/fr.json'?new Response(JSON.stringify({'Done.':'Terminé.'}),{status:200}):original(path,options);
  document.addEventListener('htmx:beforeSwap',event=>{event.detail.serverResponse=event.detail.serverResponse.replace('data-language="en"','data-language="fr"')},{once:true});
  const header=el('.topbar');document.querySelector('.tool-nav a[href="/tools/time"]').click();
  await wait(()=>el('#app').dataset.screen==='time'&&document.body.dataset.ready==='true');
  assert(el('.topbar')===header&&el('#app').dataset.language==='fr','navigation retains shell and selected language');
  el('#mode').value='Unix seconds';el('#input').value='1796817600';el('[data-action]').click();
  await wait(()=>el('#feedback').textContent==='Terminé.');
 } finally {window.fetch=original}
 `)
}
