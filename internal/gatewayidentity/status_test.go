package gatewayidentity

import (
	"aidanwoods.dev/go-paseto"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestReadinessExpiresWithoutDiscovery(t *testing.T) {
	now := time.Now().UTC()
	key := paseto.NewV4AsymmetricSecretKey()
	var available atomic.Bool
	available.Store(true)
	var instant atomic.Int64
	instant.Store(now.UnixNano())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !available.Load() {
			w.WriteHeader(503)
			return
		}
		_ = json.NewEncoder(w).Encode(document(time.Unix(0, instant.Load()), key))
	}))
	defer srv.Close()
	v, e := New(t.Context(), srv.URL, testAudience)
	if e != nil {
		t.Fatal(e)
	}
	v.now = func() time.Time { return now }
	if v.Check(t.Context()) != nil {
		t.Fatal("fresh keys")
	}
	available.Store(false)
	now = now.Add(6 * time.Minute)
	if v.Check(t.Context()) == nil {
		t.Fatal("expired keyset stayed ready")
	}
	available.Store(true)
	instant.Store(now.UnixNano())
	now = now.Add(6 * time.Second)
	if v.Check(t.Context()) != nil {
		t.Fatal("discovery did not recover")
	}
}
