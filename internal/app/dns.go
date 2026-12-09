package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"golang.org/x/net/idna"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var recordTypes = map[string]bool{"A": true, "AAAA": true, "CNAME": true, "MX": true, "TXT": true, "NS": true, "SOA": true, "PTR": true, "CAA": true}

type Record struct {
	Name string `json:"name"`
	Type int    `json:"type"`
	TTL  uint32 `json:"TTL"`
	Data string `json:"data"`
}
type DNSResult struct {
	Status    int      `json:"Status"`
	TC        bool     `json:"TC"`
	RD        bool     `json:"RD"`
	RA        bool     `json:"RA"`
	AD        bool     `json:"AD"`
	CD        bool     `json:"CD"`
	Answer    []Record `json:"Answer"`
	Authority []Record `json:"Authority"`
	Resolver  string   `json:"resolver"`
	Truncated bool     `json:"truncated"`
}
type Resolver struct {
	endpoint string
	client   *http.Client
	slots    chan struct{}
}

func NewResolver(endpoint string) *Resolver {
	return &Resolver{endpoint: endpoint, slots: make(chan struct{}, 8), client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func dnsName(name, kind string) (string, error) {
	if !recordTypes[kind] {
		return "", errors.New("unsupported record type")
	}
	if ip, e := netip.ParseAddr(name); e == nil {
		if kind != "PTR" {
			return "", errors.New("IP addresses require PTR")
		}
		ip = ip.Unmap()
		if ip.Is4() {
			b := ip.As4()
			return strings.Join([]string{strconv.Itoa(int(b[3])), strconv.Itoa(int(b[2])), strconv.Itoa(int(b[1])), strconv.Itoa(int(b[0])), "in-addr.arpa"}, "."), nil
		}
		b := ip.As16()
		raw := hex.EncodeToString(b[:])
		var out strings.Builder
		for i := len(raw) - 1; i >= 0; i-- {
			out.WriteByte(raw[i])
			out.WriteByte('.')
		}
		return out.String() + "ip6.arpa", nil
	}
	name = strings.TrimSuffix(name, ".")
	if name == "" {
		return "", errors.New("enter a DNS name")
	}
	labels := strings.Split(name, ".")
	for i, label := range labels {
		if strings.IndexFunc(label, func(r rune) bool { return r > 127 }) >= 0 {
			var e error
			label, e = idna.Lookup.ToASCII(label)
			if e != nil {
				return "", errors.New("invalid international DNS name")
			}
		}
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", errors.New("invalid DNS label")
		}
		for _, c := range strings.ToLower(label) {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", errors.New("enter a DNS name, not a URL")
			}
		}
		labels[i] = strings.ToLower(label)
	}
	name = strings.Join(labels, ".")
	if len(name) > 253 {
		return "", errors.New("DNS name is too long")
	}
	return name + ".", nil
}
func (d *Resolver) lookup(ctx context.Context, name, kind string) (DNSResult, error) {
	var out DNSResult
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	u, e := url.Parse(d.endpoint)
	if e != nil {
		return out, errors.New("resolver configuration error")
	}
	q := u.Query()
	q.Set("name", name)
	q.Set("type", kind)
	u.RawQuery = q.Encode()
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return out, errors.New("resolver configuration error")
	}
	req.Header.Set("Accept", "application/dns-json")
	res, e := d.client.Do(req)
	if e != nil {
		return out, errors.New("DNS resolver unavailable or timed out")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return out, errors.New("DNS resolver returned an HTTP error")
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (64<<10)+1))
	if e != nil || len(b) > 64<<10 {
		return out, errors.New("DNS resolver response exceeded its limit or was interrupted")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil || fields["Status"] == nil || json.Unmarshal(b, &out) != nil || out.Status < 0 || out.Status > 4095 {
		return out, errors.New("invalid DNS resolver response")
	}
	out.Resolver = u.Host
	remaining := 100
	for _, records := range []*[]Record{&out.Answer, &out.Authority} {
		if len(*records) > remaining {
			*records = (*records)[:remaining]
			out.Truncated = true
		}
		remaining -= len(*records)
	}
	out.Truncated = out.Truncated || out.TC
	return out, nil
}
func (a *Server) dns(w http.ResponseWriter, r *http.Request) {
	content, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || content != "application/json" {
		reply(w, 415, map[string]string{"error": "Use application/json."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var input struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		reply(w, 400, map[string]string{"error": "Expected a name and record type within 4 KiB."})
		return
	}
	name, e := dnsName(input.Name, input.Type)
	if e != nil {
		reply(w, 400, map[string]string{"error": e.Error()})
		return
	}
	select {
	case a.dnsResolver.slots <- struct{}{}:
		defer func() { <-a.dnsResolver.slots }()
	default:
		w.Header().Set("Retry-After", "1")
		reply(w, 429, map[string]string{"error": "DNS lookup is busy. Try again."})
		return
	}
	result, e := a.dnsResolver.lookup(r.Context(), name, input.Type)
	if e != nil {
		reply(w, 502, map[string]string{"error": e.Error()})
		return
	}
	reply(w, 200, result)
}
