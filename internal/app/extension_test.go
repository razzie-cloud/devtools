package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/razzie-cloud/devtools/tests/browser"
)

// Exercise each module through the production shell and its unchanged CSP.
func testToolBrowser(t *testing.T, slug, script string) {
	t.Helper()
	if os.Getenv("CHROMIUM_EXECUTABLE_PATH") == "" {
		t.Skip("set CHROMIUM_EXECUTABLE_PATH for real-browser coverage")
	}
	var f *fixture
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.sign(r, true); f.handler.ServeHTTP(w, r) }))
	defer server.Close()
	f = newFixture(t, server.URL, http.NotFoundHandler())
	b := browser.Start(func(r browser.Request) browser.Response {
		if !strings.HasPrefix(r.URL, server.URL+"/") || r.Method != "GET" {
			return browser.Response{Status: 403}
		}
		req, err := http.NewRequest(r.Method, r.URL, nil)
		if err != nil {
			panic(err)
		}
		for k, v := range r.Headers {
			req.Header.Set(k, v)
		}
		res, err := server.Client().Do(req)
		if err != nil {
			panic(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			panic(err)
		}
		headers := map[string]string{}
		for k, v := range res.Header {
			if k != "Content-Length" {
				headers[k] = strings.Join(v, ", ")
			}
		}
		return browser.Response{Status: res.StatusCode, Body: data, Headers: headers}
	})
	defer b.Close()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: %v", slug, r)
		}
	}()
	b.Navigate(server.URL + "/tools/" + slug)
	b.Run(`await wait(()=>document.body.dataset.ready==='true');const tool=await import('/static/tools/` + slug + `.js');` + script)
	b.AssertNoErrors()
}

func TestExpandedNavigation(t *testing.T) {
	testToolBrowser(t, "json-explorer", `
 const header=el('.topbar');
 for(const slug of ['convert','sql','xml','numbers','text','unicode','regex','encoding','qr','cron','ip','certificates','passwords','chmod','http','colors','json-explorer']) {
  const previous=document.querySelector('.field textarea,.field input:not([type=checkbox])');
  if(previous)previous.value='sentinel-private-navigation';
  const link=[...document.querySelectorAll('.tool-nav a')].find(a=>a.getAttribute('href')==='/tools/'+slug);
  assert(link,'direct navigation link '+slug);const category=link.closest('details');if(!category.open){category.querySelector('summary').click();await frame();}assert(visible(link),'expanded navigation link '+slug);link.click();
  await wait(()=>el('#app').dataset.screen===slug&&document.body.dataset.ready==='true');
  await wait(()=>!document.querySelector('.htmx-settling'));
  assert(el('.topbar')===header,'header retained for '+slug);assert(el('[data-category="'+category.dataset.category+'"]').open,'expanded category retained for '+slug);
  assert(location.pathname==='/tools/'+slug,'URL matches '+slug);
  assert([...document.querySelectorAll('.field textarea,.field input')].every(e=>!e.value.includes('sentinel')),'draft discarded for '+slug);
  assert(!JSON.stringify(localStorage).includes('sentinel')&&!JSON.stringify(sessionStorage).includes('sentinel'),'navigation input remains temporary');
  assert(el('.output-empty'),'fresh output for '+slug);
 }
 el('#mode').value='Structural comparison';el('#mode').dispatchEvent(new Event('change',{bubbles:true}));
 assert(!el('[data-field="right"]').hidden,'module controls work after HTMX');
 assert(el('.panel').querySelectorAll('.status-note').length===1,'module note initialized once');
 `)
}
