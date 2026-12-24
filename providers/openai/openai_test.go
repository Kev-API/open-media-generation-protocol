package openai

import (
	"errors"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/core/providertest"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestShapes(t *testing.T) {
	for _, raw := range []string{`{"data":{"b64_json":"eA=="}}`, `{"data":[{"url":"https://files.example/1"},{"b64_json":"eA=="},{"revised_prompt":"note"}]}`} {
		r, e := Image(strings.NewReader(raw))
		if e != nil || len(r.Files) != 1 || string(r.Files[0].Inline) != "x" {
			t.Fatal(r, e)
		}
	}
	for _, raw := range []string{`{"error":{},"data":{"url":"https://example.com"}}`, `{"data":[{},{}]}`, `{"data":{"b64_json":"%%%"}}`, `{"data":{"url":"http://example.com"}}`, `{"data":[{"url":"a"},{"url":"b"}]}`} {
		if _, e := Image(strings.NewReader(raw)); e == nil {
			t.Fatal(raw)
		}
	}
}
func TestProtocol(t *testing.T) {
	for _, k := range []string{"image", "video"} {
		var paths []string
		p := core.Profile{ID: k, Family: "openai", Revision: "1", Upstream: "demo", MaxCount: 1, MIME: "image/png", Operation: k + ".generate"}
		if k == "video" {
			p.MIME = "video/mp4"
			p.Durations = []int{4}
		}
		c := transport.Client{Base: "https://api.example/v1", Token: "test", Transport: rt(func(r *http.Request) (*http.Response, error) {
			paths = append(paths, r.Method+" "+r.URL.Path)
			if (r.URL.Host == "api.example") != (r.Header.Get("Authorization") == "Bearer test") {
				t.Fatal("credential scope")
			}
			s := map[string]string{"/v1/images/generations": `{"data":{"url":"https://files.example/a"}}`, "/v1/videos": `{"id":"id1"}`, "/v1/videos/id1": `{"status":"completed"}`}[r.URL.Path]
			if s == "" {
				s = "sample"
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(s))}, nil
		})}
		a, e := New(p, c)
		if e != nil {
			t.Fatal(e)
		}
		req := core.Request{Model: k, Operation: p.Operation, Input: []core.Input{{Type: "text", Role: "prompt", Text: "x"}}}
		providertest.Check(t, a, req)
		job, _ := p.Validate(req)
		r, e := a.Submit(t.Context(), job)
		if e != nil {
			t.Fatal(e)
		}
		expected := []string{"POST /v1/images/generations", "GET /a"}
		if k == "video" {
			b, _ := New(p, c)
			r, e = b.Poll(t.Context(), r.Remote)
			expected = []string{"POST /v1/videos", "GET /v1/videos/id1", "GET /v1/videos/id1/content"}
		}
		if e != nil || len(r.Files) != 1 {
			t.Fatal(r, e)
		}
		f, e := a.Fetch(t.Context(), r.Files[0])
		if e != nil {
			t.Fatal(e)
		}
		f.Close()
		if !slices.Equal(paths, expected) {
			t.Fatal(paths)
		}
		c.Transport = rt(func(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF })
		a, _ = New(p, c)
		_, e = a.Submit(t.Context(), job)
		if !errors.Is(e, core.ErrUnknown) {
			t.Fatal(e)
		}
	}
}
