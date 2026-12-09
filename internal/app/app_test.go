package app

import (
	"aidanwoods.dev/go-paseto"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/razzie-cloud/devtools/internal/config"
	"github.com/razzie-cloud/devtools/internal/gatewayidentity"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const userID = "dd9dd321-d642-4391-8179-14cd80ba7197"

type fixture struct {
	handler http.Handler
	cfg     config.Config
	key     paseto.V4AsymmetricSecretKey
	kid     string
}

func newFixture(t *testing.T, origin string, resolver http.Handler) *fixture {
	t.Helper()
	f := &fixture{key: paseto.NewV4AsymmetricSecretKey()}
	sum := sha256.Sum256(f.key.Public().ExportBytes())
	f.kid = hex.EncodeToString(sum[:16])
	now := time.Now().UTC()
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": "https://auth.example", "expires_at": now.Add(5 * time.Minute), "keys": []any{map[string]any{"kid": f.kid, "public_key": f.key.Public().ExportHex(), "not_before": now.Add(-time.Hour), "expires_at": now.Add(time.Hour)}}})
	}))
	t.Cleanup(gateway.Close)
	dns := httptest.NewServer(resolver)
	t.Cleanup(dns.Close)
	f.cfg = config.Config{Origin: origin, LandingOrigin: "https://home.example", AccessGatewayURL: gateway.URL, DNSDoHURL: dns.URL}
	v, e := gatewayidentity.New(t.Context(), gateway.URL, origin)
	if e != nil {
		t.Fatal(e)
	}
	f.handler, e = New(f.cfg, v, nil)
	if e != nil {
		t.Fatal(e)
	}
	return f
}
func (f *fixture) sign(r *http.Request, admin bool) {
	now := time.Now().UTC()
	token := paseto.NewToken()
	token.SetIssuer("https://auth.example")
	token.SetAudience(f.cfg.Origin)
	token.SetSubject(userID)
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetExpiration(now.Add(time.Minute))
	token.SetString("name", "Alice <admin>")
	token.SetString("method", r.Method)
	token.SetString("uri", r.URL.RequestURI())
	_ = token.Set("admin", admin)
	token.SetFooter([]byte(f.kid))
	r.Header.Set(gatewayidentity.Header, token.V4Sign(f.key, nil))
	r.Header.Set("X-Auth-Request-User", userID)
	r.Header.Set("X-Auth-Request-Name", "Alice <admin>")
}
func (f *fixture) request(method, path, body string) *http.Request {
	r := httptest.NewRequest(method, f.cfg.Origin+path, strings.NewReader(body))
	r.Header.Set("Origin", f.cfg.Origin)
	r.Header.Set("Content-Type", "application/json")
	f.sign(r, true)
	return r
}
func TestProtectedShell(t *testing.T) {
	f := newFixture(t, "https://devtools.example", http.NotFoundHandler())
	for _, path := range []string{"/", "/tools/json", "/tools/tokens", "/tools/dns"} {
		r := f.request("GET", path, "")
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Alice &lt;admin&gt;") || strings.Contains(w.Body.String(), gatewayidentity.Header) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	r := f.request("GET", "/tools/json", "")
	r.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if strings.Contains(w.Body.String(), "<html") || !strings.Contains(w.Body.String(), `id="app"`) || w.Header().Get("HX-Push-Url") != "/tools/json" {
		t.Fatal("bad fragment")
	}
	for _, change := range []func(*http.Request){func(r *http.Request) { r.Header.Del(gatewayidentity.Header) }, func(r *http.Request) { r.Header.Set("X-Auth-Request-Name", "spoof") }, func(r *http.Request) { r.Method = "POST" }, func(r *http.Request) { r.URL.RawQuery = "changed=1" }} {
		r = f.request("GET", "/", "")
		change(r)
		w = httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatal("spoof accepted", w.Code)
		}
	}
	r = f.request("GET", "/", "")
	f.sign(r, false)
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if strings.Contains(w.Body.String(), `badge green`) {
		t.Fatal("unsigned role badge")
	}
	for _, path := range []string{"/static/app.js", "/static/vendor/jsonc-parser/main.js"} {
		r = httptest.NewRequest("GET", f.cfg.Origin+path, nil)
		w = httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal("asset", w.Code)
		}
	}
	r = f.request("GET", "/healthz", "")
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatal("public probe")
	}
	r = httptest.NewRequest("GET", "http://127.0.0.1/healthz", nil)
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("private probe")
	}
}
func TestDNSName(t *testing.T) {
	for _, tc := range []struct{ name, kind, want string }{{"Example.COM.", "A", "example.com."}, {"_dmarc.example.com", "TXT", "_dmarc.example.com."}, {"bücher.example", "A", "xn--bcher-kva.example."}, {"192.0.2.10", "PTR", "10.2.0.192.in-addr.arpa"}, {"::1", "PTR", strings.Repeat("0.", 0) + "1." + strings.Repeat("0.", 31) + "ip6.arpa"}} {
		got, e := dnsName(tc.name, tc.kind)
		if e != nil || got != tc.want {
			t.Fatal(tc, got, e)
		}
	}
	for _, name := range []string{"https://example.com", "a..b", "-bad.example", strings.Repeat("x", 64) + ".com", "example.com?url=x", "x/secret", "", "192.0.2.1"} {
		if _, e := dnsName(name, "A"); e == nil {
			t.Fatal("accepted", name)
		}
	}
	if _, e := dnsName("example.com", "ANY"); e == nil {
		t.Fatal("ANY")
	}
}
func TestDNSBoundaryAndStatuses(t *testing.T) {
	var seen string
	f := newFixture(t, "https://devtools.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.Query().Get("name") + " " + r.URL.Query().Get("type")
		_, _ = w.Write([]byte(`{"Status":3,"AD":false,"Authority":[{"name":"example.","type":6,"TTL":30,"data":"untrusted <script>"}]}`))
	}))
	r := f.request("POST", "/api/dns", `{"name":"example.com","type":"A"}`)
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 200 || seen != "example.com. A" || !strings.Contains(w.Body.String(), `"Status":3`) || strings.Contains(w.Body.String(), "<script>") {
		t.Fatal(w.Code, w.Body.String(), seen)
	}
	for _, body := range []string{`{"name":"x","type":"A","resolver":"https://evil.example"}`, `{"name":"x","type":"ANY"}`, `{"name":"x","type":"A"} {}`, `{"name":"` + strings.Repeat("a", 4096) + `","type":"A"}`} {
		r = f.request("POST", "/api/dns", body)
		w = httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
	r = f.request("POST", "/api/dns", `{"name":"x","type":"A"}`)
	r.Header.Set("Origin", "https://other.example")
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("origin")
	}
	r = f.request("POST", "/api/dns", `{}`)
	r.Header.Set("Content-Type", "text/plain")
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 415 {
		t.Fatal("type")
	}
}
func TestDNSUpstreamLimits(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{{"invalid", `{"Answer":[]}`, 200}, {"oversize", strings.Repeat(" ", 65537), 200}, {"http-error", "error", 500}, {"redirect", "", 302}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "https://devtools.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.invalid/sensitive")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			w := httptest.NewRecorder()
			f.handler.ServeHTTP(w, f.request("POST", "/api/dns", `{"name":"x","type":"A"}`))
			if w.Code != 502 || strings.Contains(w.Body.String(), "sensitive") {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	records := make([]Record, 110)
	for i := range records {
		records[i] = Record{Name: "x.", Type: 1, Data: "192.0.2.1"}
	}
	f := newFixture(t, "https://devtools.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(DNSResult{Answer: records})
	}))
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, f.request("POST", "/api/dns", `{"name":"x","type":"A"}`))
	var result DNSResult
	_ = json.Unmarshal(w.Body.Bytes(), &result)
	if len(result.Answer) != 100 || !result.Truncated {
		t.Fatal("record cap")
	}
}
func TestDNSConcurrency(t *testing.T) {
	entered, release := make(chan struct{}, 8), make(chan struct{})
	f := newFixture(t, "https://devtools.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		_, _ = w.Write([]byte(`{"Status":0}`))
	}))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			f.handler.ServeHTTP(w, f.request("POST", "/api/dns", `{"name":"x","type":"A"}`))
			if w.Code != 200 {
				t.Error(w.Code)
			}
		}()
	}
	for i := 0; i < 8; i++ {
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			close(release)
			t.Fatal("lookup not started")
		}
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, f.request("POST", "/api/dns", `{"name":"x","type":"A"}`))
	close(release)
	wg.Wait()
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal("concurrency cap", w.Code)
	}
}
func TestDNSDeadline(t *testing.T) {
	f := newFixture(t, "https://devtools.example", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	a := NewResolver(f.cfg.DNSDoHURL)
	a.client.Timeout = 20 * time.Millisecond
	_, e := a.lookup(t.Context(), "x.", "A")
	if e == nil {
		t.Fatal("timeout")
	}
}
func TestNoDNSInputLogs(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	f := newFixture(t, "https://devtools.example", http.NotFoundHandler())
	r := f.request("POST", "/api/dns", `{"name":"sensitive-label.example","type":"A"}`)
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if bytes.Contains(w.Body.Bytes(), []byte("sensitive-label")) || strings.Contains(logs.String(), "sensitive-label") {
		t.Fatal("error echoed query")
	}
}
