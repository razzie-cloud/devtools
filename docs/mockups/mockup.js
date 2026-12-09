"use strict";
(() => {
const samples = {"json": "{\"id\":9007199254740993,\"name\":\"Example\",\"enabled\":true}", "tokens": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJleGFtcGxlLXVzZXIiLCJuYW1lIjoiRGVtbyIsImV4cCI6MTg5MzQ1NjAwMH0.ZXhhbXBsZS1zaWduYXR1cmU", "time": "1796817600", "encoding": "Hello, world!", "urls": "https://example.com/search?tag=go&tag=web#results", "uuid": "019b0348-0200-7000-8000-000000000001", "diff": "service: devtools\ntimeout: 3s\nretries: 0", "hashes": "abc", "dns": "example.com"};
const find = (selector) => document.querySelector(selector);
const screen = find('#app').dataset.screen;
const feedback = (text) => { if (find('#feedback')) find('#feedback').textContent = text; };
const clear = () => {
  htmx.trigger(find('#app'), 'htmx:abort');
  document.querySelectorAll('textarea,input:not([type=checkbox])').forEach(e => { e.value = ''; e.removeAttribute('value'); });
  if(find('#result')) { find('#result').replaceChildren(); const empty=document.createElement('div'); empty.className='output-empty'; empty.textContent='Run the example to see its output.'; find('#result').append(empty); }
  feedback('');
};
find('#load-sample')?.addEventListener('click', () => {
  find('#input').value = samples[screen];
  if(find('#input-right')) find('#input-right').value='service: devtools\ntimeout: 5s\nretries: 0';
  feedback('Sample loaded. Actions display fixed examples.');
});
find('#clear')?.addEventListener('click', clear);
find('#copy')?.addEventListener('click', async () => {
  const result=find('#result');
  if(result.querySelector('.output-empty')) { feedback('Run an example before copying.'); return; }
  try { await navigator.clipboard.writeText((result.querySelector('[data-copy]') || result).textContent); feedback('Output copied.'); }
  catch { feedback('Copy failed. Select the output and copy it manually.'); }
});
if(screen==='index') {
  const filter = () => {
    const query=find('#search').value.toLowerCase(), category=find('#category').value, favorites=find('#favorites-only').checked;
    document.querySelectorAll('.tool-card').forEach(card => { card.hidden=!(card.textContent.toLowerCase().includes(query) && (category==='All categories'||card.dataset.category===category) && (!favorites||card.querySelector('.favorite').getAttribute('aria-pressed')==='true')); });
    find('#no-results').hidden=!!document.querySelector('.tool-card:not([hidden])');
  };
  for(const name of ['search','category','favorites-only']) find('#'+name).addEventListener('input',filter);
  document.querySelectorAll('.favorite').forEach(button => button.addEventListener('click',()=> { const pressed=button.getAttribute('aria-pressed')!=='true'; button.setAttribute('aria-pressed',String(pressed)); button.textContent=pressed?'★':'☆'; feedback(pressed?'Added to preview favorites. Favorites reset when you leave this page.':'Removed from preview favorites.'); filter(); }));
  const favorites = () => { if(location.hash==='#favorites') { find('#favorites-only').checked=true; filter(); } };
  addEventListener('hashchange', favorites); favorites();
}
// Drop editor contents before leaving; browser history never restores a draft.
addEventListener('pagehide', clear);
addEventListener('pageshow', event => { if(event.persisted) clear(); });
document.body.dataset.ready='true';
})();
