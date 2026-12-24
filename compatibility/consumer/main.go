// Command consumer exercises two local services using only the published HTTP contract.
// The program has no shared client, schema generator or runtime dependency.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

type observer struct {
	origin, token, key string
	http               *http.Client
}

type snapshot struct {
	ID, Status, Model, Operation string
	Revision                     int
	Outputs                      []struct{ ID, Type, Role string }
	Usage                        struct {
		Count int `json:"image_count"`
	}
}

func ensure(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}

func (o observer) read(verb, path string, body []byte, status int, target any) (http.Header, []byte) {
	req, err := http.NewRequest(verb, o.origin+"/v1/"+path, bytes.NewReader(body))
	ensure(err == nil, "invalid HTTP request")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.token)
	req.Header.Set("OMGP-Version", "v0.1.0-draft")
	req.Header.Set("Idempotency-Key", o.key)
	res, err := o.http.Do(req)
	ensure(err == nil, "request failed")
	defer res.Body.Close()
	ensure(res.StatusCode == status, fmt.Sprintf("HTTP %d, expected %d", res.StatusCode, status))
	ensure(res.Header.Get("OMGP-Version") == "v0.1.0-draft", "wrong protocol version")
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	ensure(err == nil && len(data) < 4<<20, "invalid fixture length")
	if target != nil {
		ensure(json.Unmarshal(data, target) == nil, "invalid response")
	}
	return res.Header, data
}

func main() {
	origin, token := os.Getenv("OMGP_COMPAT_BASE_URL"), os.Getenv("OMGP_TEST_TOKEN")
	u, err := url.Parse(origin)
	ensure(err == nil && u.Scheme == "http" && u.Hostname() == "127.0.0.1" && u.Port() != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && token != "", "local fixture service and test token required")
	var raw [16]byte
	rand.Read(raw[:])
	c := observer{origin, token, hex.EncodeToString(raw[:]), &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	var caps struct {
		Model      string
		Operations []struct{ Operation string }
	}
	c.read("GET", "models/demo-image/capabilities", nil, 200, &caps)
	ensure(caps.Model == "demo-image" && len(caps.Operations) > 0 && caps.Operations[0].Operation == "image.generate", "fixture model required")
	body := []byte(`{"model":"demo-image","operation":"image.generate","input":[{"type":"text","role":"prompt","text":"fixture"}]}`)
	var accepted snapshot
	h, _ := c.read("POST", "generations", body, 202, &accepted)
	ensure(accepted.ID != "" && h.Get("Location") != "", "acceptance ID or location missing")
	var s snapshot
	next, _ := c.read("GET", "generations/by-key", nil, 200, &s)
	ensure(s.ID == accepted.ID && s.Revision >= accepted.Revision, "lost response recovery")
	deadline := time.Now().Add(30 * time.Second)
	for s.Status == "queued" || s.Status == "running" {
		delay, _ := strconv.Atoi(next.Get("Retry-After"))
		wake := time.Duration(max(delay, 1)) * time.Second
		ensure(time.Now().Add(wake).Before(deadline), "fixture wait budget")
		time.Sleep(wake)
		old := s.Revision
		s = snapshot{}
		next, _ = c.read("GET", "generations/"+url.PathEscape(accepted.ID), nil, 200, &s)
		ensure(s.Revision >= old && s.ID == accepted.ID, "identity or revision")
	}
	ensure(s.Status == "succeeded" && s.Usage.Count == 1 && s.Operation == "image.generate" && s.Model == caps.Model && len(s.Outputs) == 1 && s.Outputs[0].Role == "primary" && s.Outputs[0].Type == "image", "delivery mismatch")
	_, b := c.read("GET", "assets/"+url.PathEscape(s.Outputs[0].ID)+"/content", nil, 200, nil)
	_, err = png.Decode(bytes.NewReader(b))
	ensure(err == nil, "unreadable PNG")
	fmt.Println("Independent Go consumer verified task recovery, usage and PNG download")
}
