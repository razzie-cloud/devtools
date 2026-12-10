package app

import "testing"

func TestToolHTTP(t *testing.T) {
	testToolBrowser(t, "http", `
const lookupStatus=input=>tool.run({mode:'Status codes',input});
const inspect=input=>tool.run({mode:'Headers',input,context:'Response'});
const cache=(input,context='Response')=>tool.run({mode:'Cache-Control',input,context});
const row=(result,name)=>result.rows.find(r=>r[0]===name)?.[1];
assert(lookupStatus('404').text.includes('404 Not Found')&&lookupStatus('404').text.includes('RFC 9110 §15.5.5'),'registered status and primary reference');
assert(lookupStatus('4xx').text.includes('429 Too Many Requests')&&!lookupStatus('4xx').text.includes('503 Service Unavailable'),'status class search');
assert(lookupStatus('unprocessable').text.includes('422 Unprocessable Content'),'current reason phrase');
assert(lookupStatus('104').text.includes('expires 2027-11-13'),'temporary registration explicitly dated');
assert(lookupStatus('418').text.includes('(Unused)')&&!lookupStatus('418').text.includes('teapot'),'IANA unused status');
assert(lookupStatus('599').text==='No registered status matches.','no invented nonstandard status');
assert(Number(row(lookupStatus(''),'Matching statuses'))>60,'complete assigned registry snapshot');
const raw='HTTP/1.1 200 OK\r\nSet-Cookie: a=1; Expires=Wed, 09 Dec 2026 12:00:00 GMT\r\nset-cookie: b=2; Path=/\r\nX-Empty:\r\nX-Html: <img src="https://example.test/never-fetch">\r\n\r\n';
const fields=inspect(raw);
assert(row(fields,'Fields')==='4'&&row(fields,'Distinct field names')==='3','field counts preserve repeats and ignore name case');
assert(row(fields,'Repeated field names')==='set-cookie ×2','Set-Cookie lines stay separate');
assert(fields.text.includes('Expires=Wed, 09 Dec 2026 12:00:00 GMT')&&fields.text.includes('set-cookie: b=2; Path=/'),'cookie comma/value spelling intact');
assert(fields.text.indexOf('Set-Cookie: a=1')<fields.text.indexOf('set-cookie: b=2'),'original field ordering');
assert(inspect('GET /path?x=1 HTTP/1.1\nHost: example.test').text.startsWith('GET /path?x=1 HTTP/1.1'),'optional request line');
assert(inspect('HTTP/2 204\nserver: example').text.startsWith('HTTP/2 204'),'optional browser HTTP2 status line');
assert(cache('private="Authorization, Set-Cookie", max-age="60", x-debug="a,b\\\"c"').text.includes('x-debug="a,b\\\"c"'),'quoted commas/escaped quotes preserved');
assert(cache('private="Authorization, Set-Cookie"').text.includes('restricts shared storage of its named fields'),'qualified private semantics');
assert(cache('no-cache').text.includes('does not prohibit storage'),'no-cache is distinguished from no-store');
assert(cache('s-maxage=60').text.includes('overriding max-age and Expires'),'shared freshness override');
assert(cache('max-age=9007199254740993').text.startsWith('max-age=9007199254740993'),'large seconds remain exact');
assert(cache('max-age=1, MAX-AGE=2').text.includes('Repeated directive')&&cache('max-age=1, MAX-AGE=2').text.includes('MAX-AGE=2'),'duplicates retained without winner');
assert(cache('unknown=abc').text.includes('Unknown extension directive'),'unknown cache extensions not guessed');
assert(cache('private','Request').text.includes('Not defined for this context'),'explicit request/response semantics');
assert(cache('max-stale','Request').text.includes('no value accepts any staleness'),'optional max-stale value');
assert(cache('public=yes, max-age=nope, private=Cookie').text.includes('Invalid argument'),'known invalid arguments flagged');
assert(cache('Cache-Control: no-store\nCACHE-CONTROL: max-age=0').text.includes('no-store')&&cache('Cache-Control: no-store\nCACHE-CONTROL: max-age=0').text.includes('max-age=0'),'pasted cache field lines supported');
assert(cache(', public,,').text.startsWith('public'),'empty list elements ignored');
for(const input of ['', 'Header without colon','Bad Name: value','X : value','X: value\n folded','X: value\n\tbody','X: value\n\nbody','X: a\rb','X: \u0000','X: \u007f',':method: GET','X: '+'x'.repeat(8192),Array(201).fill('X: a').join('\n'),'x'.repeat((64<<10)+1)]) {
 let failed=false;try{inspect(input)}catch{failed=true}assert(failed,'malformed/oversized headers rejected');
}
for(const input of ['', 'max-age=', 'max-age="unfinished', 'max-age=abc def', 'private="a"b"c"', 'public\nno-store','Cache-Control: public\nOther: x',Array(129).fill('public').join(',')]) {
 let failed=false;try{cache(input)}catch{failed=true}assert(failed,'malformed/oversized cache list rejected');
}
let limited=false;try{lookupStatus('x'.repeat(257))}catch{limited=true}assert(limited,'status search bound');
el('#load-sample').click();await wait(()=>el('#input').value.includes('Set-Cookie'));el('[data-action="run"]').click();
await wait(()=>el('#result').textContent.includes('set-cookie ×2'));
assert(!el('#feedback').classList.contains('error'),'production header worker');
el('#mode').value='Status codes';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(el('#context').parentElement.hidden,'status mode hides context');
el('#input').value='404';el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('404 Not Found'));
el('#mode').value='Cache-Control';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
assert(!el('#context').parentElement.hidden,'cache context visible');
el('#input').value='no-store, max-age=60';el('[data-action="run"]').click();await wait(()=>el('#result').textContent.includes('Forbids storage'));
el('#mode').value='Headers';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
el('#input').value='X-Test: <img src="https://example.test/never-fetch">';el('[data-action="run"]').click();
await wait(()=>el('#result').textContent.includes('<img src='));assert(!document.querySelector('#result img')&&!document.querySelector('#result a'),'untrusted values remain plain text');
el('#clear').click();assert(!el('#input').value&&!!document.querySelector('.output-empty'),'Clear removes HTTP text/results');
 `)
}
