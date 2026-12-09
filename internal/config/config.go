package config

import (
	"errors"
	"flag"
	"github.com/razzie-cloud/devtools/internal/gatewayidentity"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type Config struct{ Port, Origin, LandingOrigin, AccessGatewayURL, DNSDoHURL, LogLevel string }

func Load(args []string, env func(string) string) (Config, error) {
	var c Config
	f := flag.NewFlagSet("devtools", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	for _, v := range []struct {
		p              *string
		flag, env, def string
	}{
		{&c.Port, "port", "SERVICE_PORT", "8080"}, {&c.Origin, "origin", "ORIGIN", ""}, {&c.LandingOrigin, "landing-origin", "LANDING_ORIGIN", "https://home.razzie.cloud"}, {&c.AccessGatewayURL, "access-gateway-url", "ACCESS_GATEWAY_URL", ""}, {&c.DNSDoHURL, "dns-doh-url", "DNS_DOH_URL", "https://cloudflare-dns.com/dns-query"}, {&c.LogLevel, "log-level", "LOG_LEVEL", "INFO"},
	} {
		value := env(v.env)
		if value == "" {
			value = v.def
		}
		f.StringVar(v.p, v.flag, value, v.env)
	}
	if f.Parse(args) != nil || f.NArg() != 0 {
		return c, errors.New("invalid command-line configuration")
	}
	port, e := strconv.Atoi(c.Port)
	if e != nil || port < 1 || port > 65535 {
		return c, errors.New("invalid SERVICE_PORT")
	}
	for name, value := range map[string]string{"ORIGIN": c.Origin, "LANDING_ORIGIN": c.LandingOrigin, "ACCESS_GATEWAY_URL": c.AccessGatewayURL} {
		if value == "" || gatewayidentity.ValidateURL(value) != nil {
			return c, errors.New(name + " must be an exact http(s) origin")
		}
		u, _ := url.Parse(value)
		if strings.ContainsAny(u.Hostname(), " \\%") || strings.HasSuffix(u.Host, ":") || strings.Contains(value, "#") {
			return c, errors.New("invalid " + name)
		}
		if p := u.Port(); p != "" {
			n, e := strconv.Atoi(p)
			if e != nil || n < 1 || n > 65535 {
				return c, errors.New("invalid origin port")
			}
		}
	}
	u, e := url.Parse(c.DNSDoHURL)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(c.DNSDoHURL, "#") {
		return c, errors.New("DNS_DOH_URL must be an HTTPS endpoint without credentials, query or fragment")
	}
	if strings.HasSuffix(u.Host, ":") {
		return c, errors.New("invalid DNS_DOH_URL port")
	}
	if p := u.Port(); p != "" {
		n, e := strconv.Atoi(p)
		if e != nil || n < 1 || n > 65535 {
			return c, errors.New("invalid DNS_DOH_URL port")
		}
	}
	c.LogLevel = strings.ToUpper(c.LogLevel)
	switch c.LogLevel {
	case "DEBUG", "INFO", "WARN", "ERROR":
	default:
		return c, errors.New("invalid LOG_LEVEL")
	}
	return c, nil
}
func (c Config) Address() string { return net.JoinHostPort("", c.Port) }
