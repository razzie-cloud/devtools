package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/razzie-cloud/devtools/internal/config"
	"github.com/razzie-cloud/devtools/internal/gatewayidentity"
	"github.com/razzie-cloud/devtools/internal/health"
	"github.com/razzie-cloud/devtools/internal/locale"
	"github.com/razzie-cloud/devtools/internal/logging"
	"github.com/razzie-cloud/devtools/internal/web"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Server struct {
	cfg         config.Config
	host        string
	verifier    *gatewayidentity.Verifier
	health      *health.Monitor
	dnsResolver *Resolver
	templates   *template.Template
	mux         *http.ServeMux
}

func New(cfg config.Config, v *gatewayidentity.Verifier, h *health.Monitor) (http.Handler, error) {
	if v == nil {
		return nil, errors.New("signed gateway identity is required")
	}
	t, e := template.New("pages").Funcs(template.FuncMap{"categories": func() []string { return []string{"Data", "Text", "Security", "Networking"} }}).Parse(web.Templates)
	if e != nil {
		return nil, e
	}
	u, _ := url.Parse(cfg.Origin)
	a := &Server{cfg: cfg, host: u.Host, verifier: v, health: h, dnsResolver: NewResolver(cfg.DNSDoHURL), templates: t, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /{$}", a.page)
	a.mux.HandleFunc("GET /tools/{slug}", a.page)
	a.mux.HandleFunc("POST /api/dns", a.dns)
	return logging.Middleware(a), nil
}
func (a *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; worker-src 'self'; form-action 'none'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'")
	if r.Host != a.host {
		host := r.Host
		if h, _, e := net.SplitHostPort(host); e == nil {
			host = h
		}
		ip := net.ParseIP(host)
		if (host == "localhost" || ip != nil && (ip.IsPrivate() || ip.IsLoopback())) && a.health.Handle(w, r) {
			return
		}
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/static/") {
		logging.SetRoute(r.Context(), "/static/")
		web.ServeStatic(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	_, pattern := a.mux.Handler(r)
	logging.SetRoute(ctx, pattern)
	if a.verifier.Verify(r, false) != nil {
		w.Header().Set("HX-Refresh", "true")
		reply(w, 401, map[string]string{"error": "Your cloud session expired. Reload to sign in again."})
		return
	}
	id, e := uuid.Parse(r.Header.Get("X-Auth-Request-User"))
	if e != nil || id == uuid.Nil {
		reply(w, 403, map[string]string{"error": "Verified identity required."})
		return
	}
	if r.Method == http.MethodPost && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != a.cfg.Origin) {
		reply(w, 403, map[string]string{"error": "Submit this request from Dev Tools."})
		return
	}
	a.mux.ServeHTTP(w, r)
}

type view struct {
	Language                                     locale.Language
	UserID, Name, Home, Account, Resolver, Title string
	Admin                                        bool
	Tool                                         *Tool
	Tools                                        []Tool
}

func (v view) T(s string) string { return v.Language.T(s) }
func (a *Server) page(w http.ResponseWriter, r *http.Request) {
	lang := locale.Select(r.Header.Get("Accept-Language"))
	v := view{Language: lang, UserID: r.Header.Get("X-Auth-Request-User"), Name: r.Header.Get("X-Auth-Request-Name"), Admin: a.verifier.IsAdmin(r), Home: a.cfg.LandingOrigin, Account: a.verifier.AccountURL(a.cfg.LandingOrigin), Tools: Tools, Title: "Dev Tools"}
	if slug := r.PathValue("slug"); slug != "" {
		for i := range Tools {
			if Tools[i].Slug == slug {
				v.Tool = &Tools[i]
				v.Title = Tools[i].Name
				break
			}
		}
		if v.Tool == nil {
			http.NotFound(w, r)
			return
		}
	}
	u, _ := url.Parse(a.cfg.DNSDoHURL)
	v.Resolver = u.Host
	name := "page"
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
		name = "app"
		w.Header().Set("HX-Push-Url", r.URL.Path)
	}
	var out bytes.Buffer
	if a.templates.ExecuteTemplate(&out, name, v) != nil {
		http.Error(w, "Unable to render page.", 500)
		return
	}
	w.Header().Set("Vary", "HX-Request, HX-History-Restore-Request, Accept-Language")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method != http.MethodHead {
		_, _ = w.Write(out.Bytes())
	}
}
func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
