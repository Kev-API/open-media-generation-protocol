package minimax

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/core/providertest"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }
func TestNative(t *testing.T) {
	p := core.Profile{ID: "video", Family: "minimax", Revision: "1", Upstream: "MiniMax-H3", Operation: "video.generate", MIME: "video/mp4", MaxCount: 1, Durations: []int{4, 15}}
	req := core.Request{Model: p.ID, Operation: p.Operation, Input: []core.Input{{Role: "prompt", Type: "text", Text: "blue lake"}}}
	var body string
	posts := 0
	c := transport.Client{Base: "https://api.example", Token: "local", FileHosts: []string{"assets.example"}, Transport: mock(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "assets.example" {
			if r.Header.Get("Authorization") != "" || r.URL.Path != "/a" {
				t.Fatal("unexpected download")
			}
		} else {
			if r.Header.Get("Authorization") != "Bearer local" || r.Header.Get("X-DashScope-Async") != "" {
				t.Fatal("headers")
			}
			if r.Method == "POST" {
				posts++
				var v core.Object
				if r.URL.Path != "/v2/video_generation" || json.NewDecoder(r.Body).Decode(&v) != nil || v["model"] != "MiniMax-H3" || v["duration"] != float64(4) || v["resolution"] != "768P" || v["generate_audio"] != false || v["content"].([]any)[0].(core.Object)["text"] != "blue lake" {
					t.Fatal(v)
				}
			} else if r.Method != "GET" || r.URL.Path != "/v2/query/video_generation/abc" {
				t.Fatal("query")
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	h, e := New(p, c)
	if e != nil {
		t.Fatal(e)
	}
	providertest.Check(t, h, req)
	j, _ := p.Validate(req)
	body = `{"task_id":"abc"}`
	res, e := h.Submit(t.Context(), j)
	if e != nil || res.Remote != "abc" {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		wire string
		want error
	}{
		{`{"id":"abc","status":"running"}`, nil},
		{`{"id":"abc","status":"queued"}`, nil},
		{`{"id":"abc","status":"cancelled"}`, core.ErrRejected},
		{`{"id":"abc","status":"failed"}`, core.ErrRejected},
		{`{"id":"abc","status":"new"}`, core.ErrRetry},
		{`{"id":"abc","status":"succeeded","content":{"url":"http://assets.example/a"}}`, core.ErrOutput},
		{`{"id":"wrong","status":"running"}`, core.ErrOutput},
		{`{"id":"abc","status":"running","model":"other"}`, core.ErrOutput},
		{`{"id":"abc","status":"succeeded","model":"MiniMax-H3","content":{"url":"https://assets.example/a"},"usage":{"total_seconds":999}}`, nil},
	} {
		body = `{"task":` + tc.wire + `}`
		res, e = h.Poll(t.Context(), "abc")
		if e != tc.want || e == nil && len(res.Files) == 0 && res.Remote != "abc" {
			t.Fatal(tc, e)
		}
	}
	f, e := h.Fetch(t.Context(), res.Files[0])
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	if posts != 1 {
		t.Fatal(posts)
	}
	for _, b := range []string{"{", `{}`, `{"task_id":"a/b"}`, `{"task_id":"abc","error":{}}`} {
		body = b
		if _, e = h.Submit(t.Context(), j); e != core.ErrUnknown {
			t.Fatal(e)
		}
	}
	for _, n := range []int{-1, 3, 16} {
		p.Durations = []int{n}
		if _, e = New(p, c); e == nil {
			t.Fatal(n)
		}
		j.Seconds = n
		if _, e = h.Submit(t.Context(), j); e != core.ErrRejected {
			t.Fatal(n)
		}
	}
}
