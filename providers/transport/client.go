// Package transport restricts provider requests and separates credentialed
// control calls from anonymous retrieval of expiring media.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Client struct {
	Base, Token string
	Transport   http.RoundTripper
	// If supplied, also restrict public downloads to these exact DNS names.
	FileHosts []string
}

var safeID = regexp.MustCompile("^[a-zA-Z0-9_-][a-zA-Z0-9._~-]{0,254}$")

func ID(v string) bool { return safeID.MatchString(v) }
func valid(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Port() != "" && u.Port() != "443" {
		return nil, core.ErrRejected
	}
	return u, nil
}
func (c Client) Check() error {
	u, e := valid(c.Base)
	if e != nil || u.RawQuery != "" || c.Token == "" {
		return core.ErrRejected
	}
	return nil
}
func allowed(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, prefix := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "::/96", "64:ff9b::/96", "2002::/16", "2001:db8::/32"} {
		if netip.MustParsePrefix(prefix).Contains(ip) {
			return false
		}
	}
	return true
}
func dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, e := net.SplitHostPort(addr)
	if e != nil {
		return nil, e
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if e != nil || len(ips) == 0 {
		return nil, core.ErrRetry
	}
	for _, ip := range ips {
		if !allowed(ip) {
			return nil, core.ErrRejected
		}
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	for _, ip := range ips {
		conn, e := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if e == nil {
			return conn, nil
		}
	}
	return nil, core.ErrRetry
}

var safe = &http.Transport{DialContext: dial, TLSHandshakeTimeout: 10 * time.Second, DisableCompression: true, IdleConnTimeout: 30 * time.Second, MaxIdleConns: 32, MaxConnsPerHost: 16, MaxResponseHeaderBytes: 65536}

func (c Client) send(req *http.Request) (io.ReadCloser, error) {
	tr := c.Transport
	if tr == nil {
		tr = safe
	}
	h := http.Client{Timeout: 120 * time.Second, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := h.Do(req)
	if e == nil && r.StatusCode >= 200 && r.StatusCode < 300 {
		return r.Body, nil
	}
	if e == nil {
		r.Body.Close()
		if r.StatusCode < 500 && r.StatusCode != 408 && r.StatusCode != 429 {
			return nil, core.ErrRejected
		}
	}
	if req.Method == "POST" {
		return nil, core.ErrUnknown
	}
	return nil, core.ErrRetry
}
func (c Client) Call(ctx context.Context, path string, body any, async bool) (io.ReadCloser, error) {
	if c.Check() != nil || !strings.HasPrefix(path, "/") {
		return nil, core.ErrRejected
	}
	method := "GET"
	var reader io.Reader
	if body != nil {
		data, e := json.Marshal(body)
		if e != nil {
			return nil, core.ErrRejected
		}
		reader = bytes.NewReader(data)
		method = "POST"
	}
	q, e := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.Base, "/")+path, reader)
	if e != nil {
		return nil, core.ErrRejected
	}
	q.Header.Set("Authorization", "Bearer "+c.Token)
	if body != nil {
		q.Header.Set("Content-Type", "application/json")
	}
	if async {
		q.Header.Set("X-DashScope-Async", "enable")
	}
	return c.send(q)
}
func (c Client) Download(ctx context.Context, raw string) (io.ReadCloser, error) {
	u, e := valid(raw)
	if e != nil {
		return nil, core.ErrOutput
	}
	if len(c.FileHosts) > 0 {
		found := false
		for _, v := range c.FileHosts {
			if strings.EqualFold(u.Hostname(), v) {
				found = true
			}
		}
		if !found {
			return nil, core.ErrOutput
		}
	}
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, core.ErrOutput
	}
	return c.send(req)
}
