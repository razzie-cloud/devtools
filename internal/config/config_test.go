package config

import (
	"testing"
)

func TestConfig(t *testing.T) {
	base := map[string]string{"ORIGIN": "https://devtools.example", "ACCESS_GATEWAY_URL": "http://access-gateway:8080"}
	env := func(k string) string { return base[k] }
	c, e := Load(nil, env)
	if e != nil || c.DNSDoHURL != "https://cloudflare-dns.com/dns-query" {
		t.Fatal(c, e)
	}
	for key, values := range map[string][]string{"ORIGIN": {"", "https://user:pass@x", "https://x/path", "https://x:70000"}, "ACCESS_GATEWAY_URL": {"", "ftp://x"}, "DNS_DOH_URL": {"http://resolver/query", "https://resolver:70000/query", "https://resolver/query?token=x", "https://user:pass@resolver/query"}, "SERVICE_PORT": {"0", "65536"}, "LOG_LEVEL": {"trace"}} {
		for _, v := range values {
			old := base[key]
			base[key] = v
			_, e = Load(nil, env)
			base[key] = old
			if e == nil {
				t.Fatal("accepted", key, v)
			}
		}
	}
	c, e = Load([]string{"--port", "9090", "--log-level", "debug"}, env)
	if e != nil || c.Port != "9090" || c.LogLevel != "DEBUG" {
		t.Fatal(c, e)
	}
}
