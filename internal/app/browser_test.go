package app

import (
	"encoding/base64"
	"encoding/json"
	"github.com/razzie-cloud/devtools/tests/browser"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBrowser(t *testing.T) {
	if os.Getenv("CHROMIUM_EXECUTABLE_PATH") == "" {
		t.Skip("set CHROMIUM_EXECUTABLE_PATH for real-browser coverage")
	}
	var f *fixture
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.sign(r, true); f.handler.ServeHTTP(w, r) }))
	defer server.Close()
	var mu sync.Mutex
	var dnsInput string
	f = newFixture(t, server.URL, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		dnsInput = r.URL.Query().Get("name") + " " + r.URL.Query().Get("type")
		mu.Unlock()
		_, _ = w.Write([]byte(`{"Status":0,"Answer":[{"name":"example.com.","type":1,"TTL":300,"data":"192.0.2.10"}]}`))
	}))
	var bad []string
	var apiBodies []string
	var hungarian atomic.Bool
	var skipThemeScript atomic.Bool
	b := browser.Start(func(r browser.Request) browser.Response {
		if skipThemeScript.Load() && strings.HasSuffix(r.URL, "/static/app.js") {
			return browser.Response{Status: 200, Type: "text/javascript"}
		}
		if strings.HasPrefix(r.URL, "chrome-extension://") {
			return browser.Response{Status: 204}
		}
		if !strings.HasPrefix(r.URL, server.URL+"/") || strings.Contains(r.URL, "sentinel") || strings.Contains(r.URL, "?") || r.Method != "GET" && !(r.Method == "POST" && strings.HasSuffix(r.URL, "/api/dns")) {
			mu.Lock()
			bad = append(bad, r.Method+" "+r.URL)
			mu.Unlock()
			return browser.Response{Status: 403}
		}
		if r.Method == "POST" {
			mu.Lock()
			apiBodies = append(apiBodies, r.PostData)
			mu.Unlock()
		}
		req, e := http.NewRequest(r.Method, r.URL, strings.NewReader(r.PostData))
		if e != nil {
			panic(e)
		}
		for k, v := range r.Headers {
			req.Header.Set(k, v)
		}
		if hungarian.Load() {
			req.Header.Set("Accept-Language", "hu")
		}
		res, e := server.Client().Do(req)
		if e != nil {
			panic(e)
		}
		defer res.Body.Close()
		data, e := io.ReadAll(res.Body)
		if e != nil {
			panic(e)
		}
		if res.StatusCode >= 400 {
			mu.Lock()
			bad = append(bad, res.Status+" "+r.URL)
			mu.Unlock()
		}
		return browser.Response{Status: res.StatusCode, Type: res.Header.Get("Content-Type"), Body: data, Headers: func() map[string]string {
			h := map[string]string{}
			for k := range res.Header {
				h[k] = res.Header.Get(k)
			}
			return h
		}()}
	})
	defer b.Close()
	defer func() {
		if failure := recover(); failure != nil {
			t.Fatalf("%v\nNavigation diagnostic: %s", failure, string(b.Eval(`JSON.stringify({url:location.href,screen:document.querySelector('#app')?.dataset.screen,csp:window.cspErrors,events:window.historyEvents,active:document.activeElement?.outerHTML,groups:[...document.querySelectorAll('.tool-group')].map(g=>({category:g.dataset.category,open:g.open})),focused:document.hasFocus()})`)))
		}
	}()
	b.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.cspErrors=[];addEventListener('securitypolicyviolation',e=>cspErrors.push(e.violatedDirective));`})
	// With the app module unavailable, CSS must already match the system theme.
	skipThemeScript.Store(true)
	for _, theme := range []string{"light", "dark"} {
		b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
		for _, width := range []int{320, 390, 768, 1440} {
			b.Viewport(width, 1000)
			b.Navigate(server.URL + "/")
			b.Run(`await wait(()=>document.readyState==='complete');assert(!document.documentElement.hasAttribute('data-theme'),'CSS default before script');assert(getComputedStyle(document.documentElement).backgroundColor===` + browser.Quote(map[string]string{"light": "rgb(247, 248, 250)", "dark": "rgb(16, 23, 34)"}[theme]) + `,'system background before script');assert(document.documentElement.scrollWidth<=innerWidth,'startup overflow');assert(visible(el('.account-link')),'startup account visible');`)
			if width == 390 || width == 1440 {
				saveScreenshot(t, b, theme, "startup", width)
			}
		}
	}
	skipThemeScript.Store(false)
	for _, theme := range []string{"light", "dark", "system"} {
		b.Run(`localStorage.setItem('devtools:'+document.body.dataset.user,JSON.stringify({theme:` + browser.Quote(theme) + `}));`)
		b.Navigate(server.URL + "/")
		b.Run(`await wait(()=>document.body.dataset.ready==='true');assert(el('#theme').value===` + browser.Quote(theme) + `,'saved theme selected');assert(document.documentElement.dataset.theme===` + browser.Quote(map[string]string{"light": "light", "dark": "dark", "system": "dark"}[theme]) + `,'saved theme applied');`)
	}
	b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "light"}}})
	b.Run(`await wait(()=>document.documentElement.dataset.theme==='light');localStorage.clear();`)
	// Native category disclosures start closed, support keyboard use and retain
	// only the user's choices during same-document navigation.
	b.Navigate(server.URL + "/")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');assert([...document.querySelectorAll('.tool-group')].every(g=>!g.open),'categories start collapsed');el('.tool-group summary').focus();await frame();assert(document.activeElement===el('.tool-group summary'),'category summary focused');`)
	for _, event := range []string{"keyDown", "keyUp"} {
		params := map[string]any{"type": event, "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13}
		if event == "keyDown" {
			params["text"] = "\r"
			params["unmodifiedText"] = "\r"
		}
		b.Call("Input.dispatchKeyEvent", params)
	}
	b.Run(`await wait(()=>el('.tool-group').open);assert(visible(el('.tool-group nav a')),'keyboard reveals tool links');el('.tool-group summary').focus();await frame();assert(document.activeElement===el('.tool-group summary'),'category summary focused');`)
	for _, event := range []string{"keyDown", "keyUp"} {
		params := map[string]any{"type": event, "key": " ", "code": "Space", "windowsVirtualKeyCode": 32}
		if event == "keyDown" {
			params["text"] = " "
			params["unmodifiedText"] = " "
		}
		b.Call("Input.dispatchKeyEvent", params)
	}
	b.Run(`await wait(()=>!el('.tool-group').open);el('[data-category="Data"] summary').click();el('[data-category="Text"] summary').click();await frame();const header=el('.topbar');el('.tool-nav a[href="/tools/sql"]').click();await wait(()=>el('#app').dataset.screen==='sql'&&document.body.dataset.ready==='true');await wait(()=>!document.querySelector('.htmx-settling'));assert(el('.topbar')===header,'category navigation retains header');assert(el('[data-category="Data"]').open&&el('[data-category="Text"]').open&&!el('[data-category="Security"]').open,'independent expansion retained after swap');el('#input').value='select private_draft';el('[data-category="Data"] summary').click();await frame();assert(!el('[data-category="Data"]').open&&el('#input').value==='select private_draft','collapsing active category retains draft');el('.tool-nav a[href="/tools/diff"]').click();await wait(()=>el('#app').dataset.screen==='diff'&&document.body.dataset.ready==='true');await wait(()=>!document.querySelector('.htmx-settling'));assert(!el('[data-category="Data"]').open&&el('[data-category="Text"]').open,'manual collapse retained');history.back();await wait(()=>el('#app').dataset.screen==='sql'&&document.body.dataset.ready==='true');assert(!el('[data-category="Data"]').open,'history does not force category open');assert(!el('#input').value,'history still discards tool input');`)
	b.Navigate(server.URL + "/tools/json")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');assert([...document.querySelectorAll('.tool-group')].every(g=>!g.open),'reload resets category expansion');const x=await import('/static/tools.js');
 const input='{"id":9007199254740993,"decimal":0.1234567890123456789,"exponent":1e999,"x":1,"\\u0078":2,"child":{"x":3}}';
 const a=x.jsonTool(input,'minify');assert(a.text===input,'lossless JSON');assert(a.warning.includes('x'),'decoded duplicate names');assert(x.jsonTool(input,'format').text.includes('1e999'),'preserve exponent');
 for(const text of ['{"x":}', '{"x":1,}', '//comment\n{}','{"x":NaN}']){let failed=false;try{x.jsonTool(text)}catch(e){failed=true}assert(failed,'invalid JSON rejected');}
 assert(x.encodeText('árvíz🙂','Base64','Encode').text==='w6FydsOtevCfmYI=','Unicode base64');assert(x.encodeText('w6FydsOtevCfmYI=','Base64','Decode').text==='árvíz🙂','Unicode round trip');
 for(const text of ['YR==','a','!!!!','SGVsbG8']){let failed=false;try{x.unbase64(text)}catch{failed=true}assert(failed,'strict base64');}
 assert(x.convertTime('-1','Unix seconds','UTC').text.includes('1969-12-31T23:59:59.000Z'),'negative timestamp');assert(x.convertTime('2024-02-29T12:00:00+01:00','ISO 8601','UTC').text.includes('11:00:00'),'offset');
 for(const text of ['2025-02-29T00:00:00Z','2026-01-01T00:00:00','99999999999999999']){let failed=false;try{x.convertTime(text,text.includes('T')?'ISO 8601':'Unix seconds','UTC')}catch{failed=true}assert(failed,'date bounds');}
 const ids=x.generateUUID('UUID v7','10').text.split('\n');assert(new Set(ids).size===10&&ids.every(id=>id[14]==='7'),'unique UUID7');assert(x.inspectUUID('017f22e2-79b0-7cc3-98c4-dc0c0c07398f').rows.some(r=>r[1]==='1645557742000'),'RFC UUID7 vector');assert(x.generateUUID('UUID v4','1').text[14]==='4','UUID4');
 assert((await x.hashTool('abc','SHA-256')).text==='ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad','SHA256 vector');
 const mac=await x.hashTool('The quick brown fox jumps over the lazy dog','HMAC-SHA-256 generate','key');assert(mac.text==='f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8','HMAC vector');assert((await x.hashTool('The quick brown fox jumps over the lazy dog','HMAC-SHA-256 verify','key',mac.text)).text==='HMAC matches.','HMAC verify');assert(x.randomString(64,'Hex').text.match(/^[a-f0-9]{64}$/),'random alphabet');
 const message=x.bytes('not JSON 🙂'),sig=new Uint8Array(64),body=new Uint8Array(message.length+64);body.set(message);body.set(sig,message.length);const token='v4.public.'+x.base64(body,true)+'.'+x.base64(x.bytes('footer'),true);const inspected=x.inspectToken(token,'PASETO');assert(inspected.text==='not JSON 🙂'&&inspected.rows.some(r=>r[1]==='footer'),'PASETO message/signature/footer');assert(x.inspectToken('v4.local.'+x.base64(new Uint8Array(64),true),'PASETO').text.includes('Encrypted'),'local encrypted');assert(x.inspectToken('v3.public.'+x.base64(sig,true),'PASETO').text.includes('unsupported'),'unsupported version');
 let failed=false;try{x.inspectToken('v4.public.AQ','PASETO')}catch{failed=true}assert(failed,'short body');
 window.testTools=x;`)
	vectors, e := os.ReadFile("../../tests/testdata/paseto-v4.json")
	if e != nil {
		t.Fatal(e)
	}
	b.Run(`const {tests}=JSON.parse(` + browser.Quote(string(vectors)) + `);const x=await import('/static/tools.js');for(const fixture of tests){if(fixture['expect-fail']||!fixture.token.startsWith('v4.'))continue;const result=x.inspectToken(fixture.token,'PASETO');if(fixture.token.startsWith('v4.public.'))assert(JSON.stringify(JSON.parse(result.text))===JSON.stringify(JSON.parse(fixture.payload)),'official PASETO message');else assert(result.text.includes('Encrypted'),'official local stays encrypted');if(fixture.footer)assert(result.rows.some(r=>r[0]==='Footer (unverified)'),'official footer');}assert(x.convertTime('-0.001','Unix seconds','UTC').text.includes('1969-12-31T23:59:59.999Z'),'fractional seconds');`)

	for _, theme := range []string{"light", "dark"} {
		for _, width := range []int{320, 390, 768, 1440} {
			b.Viewport(width, 1000)
			for _, tool := range append([]Tool{{Slug: "index"}}, Tools...) {
				path := "/"
				if tool.Slug != "index" {
					path = "/tools/" + tool.Slug
				}
				b.Navigate(server.URL + path)
				b.Run(`await wait(()=>document.body.dataset.ready==='true');document.documentElement.dataset.theme=` + browser.Quote(theme) + `;assert(document.documentElement.scrollWidth<=innerWidth,'no page overflow');assert(document.querySelectorAll('h1').length===1,'one heading');assert([...document.images].every(i=>i.complete&&i.naturalWidth),'loaded assets');assert(visible(el('.account-link')),'visible identity');assert(cspErrors.length===0,'CSP');const buttons=[...document.querySelectorAll('.tool-actions button')];if(buttons.length){const heights=buttons.map(b=>b.getBoundingClientRect().height);assert(Math.max(...heights)-Math.min(...heights)<1,'equal action heights');}if(innerWidth===1440&&document.querySelector('.panes')){const rects=[...document.querySelectorAll('.panes>.panel')].map(e=>e.getBoundingClientRect());assert(Math.abs(rects[0].top-rects[1].top)<1,'panel edges');const titles=[...document.querySelectorAll('.panel-title')].map(e=>e.getBoundingClientRect());assert(Math.abs(titles[0].bottom-titles[1].bottom)<1,'panel heading baselines');}const selects=[...document.querySelectorAll('.toolbar select')].filter(visible);assert(selects.every(s=>Math.abs(s.getBoundingClientRect().height-42)<1),'consistent option heights');`)
				if tool.Slug == "index" {
					b.Run(`assert(document.querySelectorAll('.tool-card').length===25,'complete tool inventory');assert(el('.page-heading .badge').textContent.trim()==='25 tools','dynamic tool count');assert(document.querySelectorAll('.tool-nav nav').length===7,'grouped tool navigation');el('#search').value='sentinel-no-match';el('#search').dispatchEvent(new Event('input',{bubbles:true}));assert(!el('#no-results').hidden,'empty search');el('#search').value='';el('#search').dispatchEvent(new Event('input',{bubbles:true}));el('.favorite').click();el('.tool-card a').focus();assert(getComputedStyle(el('.tool-card')).outlineStyle==='solid','gold focus');`)
				} else {
					b.Run(`el('#load-sample').click();await wait(()=>el('#feedback').textContent==='Sample loaded.');el('[data-action]').click();await wait(()=>!document.querySelector('.output-empty')||el('#feedback').classList.contains('error'));assert(!el('#feedback').classList.contains('error'),'tool success: '+el('#feedback').textContent);await frame();assert(document.documentElement.scrollWidth<=innerWidth,'result does not overflow');assert(cspErrors.length===0,'result CSP');`)
				}
				if tool.Slug == "chmod" {
					b.Run(`el('#mode').value='Checkboxes';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));await frame();assert(!el('#permission-groups').hidden,'visible permissions grid');assert(document.documentElement.scrollWidth<=innerWidth,'permission grid overflow');for(const group of document.querySelectorAll('#permission-groups fieldset')){const boxes=[...group.querySelectorAll('input')].map(e=>e.getBoundingClientRect());assert(Math.max(...boxes.map(r=>r.left))-Math.min(...boxes.map(r=>r.left))<1,'checkbox shared edges');}el('[data-action]').click();await wait(()=>!el('[data-action]').disabled);`)
					saveScreenshot(t, b, theme, "chmod-checkboxes", width)
				}
				if tool.Slug == "passwords" {
					b.Run(`const boxes=[...document.querySelectorAll('.checkbox-field input')].map(e=>e.getBoundingClientRect());assert(Math.max(...boxes.map(r=>r.left))-Math.min(...boxes.map(r=>r.left))<1,'password checkbox shared edges');`)
				}
				if tool.Slug == "index" {
					checkSidebarLayout(b)
					b.Run(`assert([...document.querySelectorAll('.tool-group')].every(g=>!g.open),'directory categories collapsed');if(innerWidth>760){const summaries=[...document.querySelectorAll('.tool-group summary')];const rects=summaries.map(e=>e.getBoundingClientRect());assert(rects.every(r=>r.height>=42),'category target heights');assert(Math.max(...rects.map(r=>r.left))-Math.min(...rects.map(r=>r.left))<1,'category shared left edges');summaries.forEach(s=>s.click());await frame();assert([...document.querySelectorAll('.tool-group')].every(g=>g.open),'categories expand independently');assert([...document.querySelectorAll('.tool-nav a')].every(visible),'expanded tool links visible');assert(document.documentElement.scrollWidth<=innerWidth,'expanded sidebar overflow');}`)
					checkSidebarLayout(b)
					saveScreenshot(t, b, theme, "sidebar-expanded", width)
					b.Run(`if(innerWidth>760){document.querySelectorAll('.tool-group summary').forEach(s=>s.click());await frame();}`)
				}
				saveScreenshot(t, b, theme, tool.Slug, width)
				if tool.Slug != "index" {
					b.Run(`const input=document.querySelector('.field textarea,.field input:not([type=checkbox])');if(input)input.value='sentinel-private-input';el('#clear').click();assert([...document.querySelectorAll('.field textarea,.field input:not([type=checkbox])')].every(e=>!e.value)&&!!document.querySelector('.output-empty'),'Clear');assert(!JSON.stringify(localStorage).includes('sentinel')&&!JSON.stringify(sessionStorage).includes('sentinel'),'no input storage');`)
				}
			}
		}
	}
	b.Viewport(1440, 1000)
	b.Navigate(server.URL + "/tools/json")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');window.shell=el('.topbar');el('#input').value='sentinel-private-input';el('.service-name').click();await wait(()=>el('#app').dataset.screen==='index');assert(el('.topbar')===window.shell,'header preserved');await wait(()=>!document.querySelector('.htmx-settling'));el('.tool-card a').click();await wait(()=>el('#app').dataset.screen==='json');assert(!el('#input').value,'navigation drops draft');await wait(()=>!document.querySelector('.htmx-settling'));`)
	t.Log("panel navigation passed")
	b.Eval(`window.historyEvents=[];for(const event of ['htmx:historyCacheMiss','htmx:historyCacheMissLoad','htmx:historyCacheMissLoadError','htmx:historyRestore','htmx:swapError','htmx:responseError'])document.addEventListener(event,e=>historyEvents.push(event+':'+(e.detail.path||'')));`)
	b.Run(`await wait(()=>location.pathname==='/tools/json');await frame();el('#input').value='sentinel-history';history.back();await wait(()=>el('#app').dataset.screen==='index');await wait(()=>!document.querySelector('.htmx-settling'));history.forward();await wait(()=>el('#app').dataset.screen==='json');assert(!el('#input').value,'history empty');`)
	t.Log("history passed")
	b.Run(`el('#input').value='{"a":1,"a":2}';el('[data-action=format]').click();await wait(()=>el('#result').textContent.includes('Duplicate'));Object.defineProperty(navigator,'clipboard',{value:{writeText:async()=>{throw Error('denied')}},configurable:true});el('#copy').click();await wait(()=>el('#feedback').textContent.includes('Copy failed'));el('#clear').click();el('#input').value='[1,2,3]';el('[data-action=format]').click();el('#clear').click();await new Promise(r=>setTimeout(r,500));assert(!!document.querySelector('.output-empty'),'late worker suppressed');`)
	b.Navigate(server.URL + "/tools/urls")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');el('#load-sample').click();el('[data-action]').click();assert(document.querySelectorAll('.query-row').length===2,'repeated query fields');const v=el('#query-1-1');v.value='edited';v.dispatchEvent(new Event('input',{bubbles:true}));assert(el('#result code').textContent.includes('tag=edited'),'edit repeated query');const host=el('#url-1');host.value='bad/host';host.dispatchEvent(new Event('input',{bubbles:true}));assert(el('#feedback').textContent==='Invalid URL component.','invalid URL edit');`)
	b.Navigate(server.URL + "/tools/tokens")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');el('#load-sample').click();el('[data-action]').click();await wait(()=>!!document.querySelector('[data-transfer]'));el('[data-transfer]').click();await wait(()=>el('#app').dataset.screen==='time');assert(el('#input').value==='1893456000','explicit transfer');assert(location.pathname==='/tools/time','transfer direct URL');el('.service-name').click();await wait(()=>el('#app').dataset.screen==='index');await wait(()=>!document.querySelector('.htmx-settling'));document.querySelector('a[href="/tools/time"]').click();await wait(()=>el('#app').dataset.screen==='time');assert(!el('#input').value,'transfer consumed once');`)
	b.Navigate(server.URL + "/tools/diff")
	b.Run(`await wait(()=>document.body.dataset.ready==='true');el('#input').value='line\n'.repeat(5001);el('[data-action]').click();await wait(()=>el('#feedback').classList.contains('error'));assert(el('#feedback').textContent.includes('5,000'),'diff line limit');assert(el('#input').value.length>0,'limit retains current input');`)
	hungarian.Store(true)
	for _, theme := range []string{"light", "dark"} {
		for _, width := range []int{320, 390, 768, 1440, 1920} {
			b.Viewport(width, 1000)
			b.Navigate(server.URL + "/")
			b.Run(`await wait(()=>document.body.dataset.ready==='true');document.documentElement.dataset.theme=` + browser.Quote(theme) + `;assert(document.documentElement.lang==='hu'&&el('h1').textContent==='Fejlesztői eszközök','Hungarian shell');assert(el('.workspace-footer>div>span:last-child').textContent==='A bemenetek csak az aktív eszközben maradnak meg. Kilépéskor törlődnek.','translated footer');`)
			checkSidebarLayout(b)
			saveScreenshot(t, b, theme, "sidebar-hu", width)
		}
	}

	b.AssertNoErrors()
	mu.Lock()
	defer mu.Unlock()
	if len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
	if dnsInput != "example.com. A" || len(apiBodies) == 0 {
		t.Fatal("DNS not exercised", dnsInput)
	}
	for _, body := range apiBodies {
		var payload map[string]any
		if json.Unmarshal([]byte(body), &payload) != nil || len(payload) != 2 || payload["name"] != "example.com" || payload["type"] != "A" {
			t.Fatal("unexpected DNS body", body)
		}
	}
}

func checkSidebarLayout(b *browser.Browser) {
	b.Run(`
 assert(!document.querySelector('.sidebar-note p'),'privacy note moved out of sidebar');
 assert(el('.workspace-footer>div').children.length===2,'footer has app name and privacy note');
 assert(document.documentElement.scrollWidth<=innerWidth,'footer does not overflow');
 if(innerWidth>760){
  scrollTo({top:0,behavior:"instant"});await frame();
  const sidebar=el('.sidebar').getBoundingClientRect(),workspace=el('.workspace').getBoundingClientRect();
  assert(Math.abs(sidebar.bottom-workspace.bottom)<1,'sidebar spans the entire page');
  const content=el('.sidebar-content').getBoundingClientRect(),theme=el('#theme').getBoundingClientRect();
  assert(Math.abs(content.top-el('.topbar').getBoundingClientRect().bottom)<1,'sidebar meets header');
  assert(Math.abs(content.bottom-innerHeight)<1,'sidebar fills available viewport');
  assert(Math.abs(content.bottom-theme.bottom-parseFloat(getComputedStyle(el('.sidebar-content')).paddingBottom))<1,'theme anchored at bottom');
  assert(el('.tool-nav').getBoundingClientRect().bottom<=el('.sidebar-note').getBoundingClientRect().top,'tool directory does not overlap theme');
  scrollTo({top:document.documentElement.scrollHeight,behavior:"instant"});await frame();
  assert(Math.abs(el('.sidebar-content').getBoundingClientRect().top-content.top)<1,'sidebar stays static during page scroll');
  assert(Math.abs(el('#theme').getBoundingClientRect().bottom-theme.bottom)<1,'theme stays anchored during page scroll');
  const footer=el('.workspace-footer>div').getBoundingClientRect(),note=el('.workspace-footer>div>span:last-child').getBoundingClientRect();
  assert(Math.abs(footer.right-note.right)<1,'privacy note aligns with footer right edge');
  scrollTo({top:0,behavior:"instant"});await frame();
 }
 `)
}

func saveScreenshot(t *testing.T, b *browser.Browser, theme, tool string, width int) {
	b.Run(`await frame();await Promise.all(document.getAnimations().map(animation=>animation.finished.catch(()=>{})));`)
	dir := os.Getenv("DEVTOOLS_SCREENSHOT_DIR")
	if dir == "" {
		return
	}
	if e := os.MkdirAll(filepath.Join(dir, theme), 0755); e != nil {
		t.Fatal(e)
	}
	var metrics struct {
		Size struct{ Height float64 } `json:"cssContentSize"`
	}
	if e := json.Unmarshal(b.Call("Page.getLayoutMetrics", nil), &metrics); e != nil {
		t.Fatal(e)
	}
	var r struct{ Data string }
	if e := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png", "captureBeyondViewport": true, "clip": map[string]any{"x": 0, "y": 0, "width": width, "height": metrics.Size.Height, "scale": 1}}), &r); e != nil {
		t.Fatal(e)
	}
	data, e := base64.StdEncoding.DecodeString(r.Data)
	if e != nil {
		t.Fatal(e)
	}
	size := "desktop"
	if width == 390 {
		size = "mobile"
	} else if width != 1440 {
		size = strconv.Itoa(width)
	}
	if e = os.WriteFile(filepath.Join(dir, theme, tool+"-"+size+".png"), data, 0644); e != nil {
		t.Fatal(e)
	}
}
