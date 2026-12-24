package openai

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
)

func TestQualifiedVideoHandle(t *testing.T) {
	p := core.Profile{ID: "clip", Family: "openai", Revision: "1", Upstream: "clip", Operation: "video.generate", MIME: "video/mp4", MaxCount: 1, Durations: []int{4}}
	job := core.Job{Profile: p, Count: 1, Seconds: 4, Prompt: "demo"}
	for _, tc := range []struct{ name, create, poll, want string }{
		{"qualified", `{"id":"demo:clip-1"}`, `{"status":"completed","id":"demo:clip-1"}`, "demo:clip-1"},
		{"two forms", `{"task_id":"demo:clip-1"}`, `{"status":"completed","id":"clip-1","task_id":"demo:clip-1","error":""}`, "demo:clip-1"},
		{"aliases at create", `{"id":"clip-1","task_id":"demo:clip-1","error":""}`, `{"status":"completed","id":"demo:clip-1"}`, "demo:clip-1"},
		{"empty error", `{"id":"clip-1","error":""}`, `{"status":"completed","id":"clip-1","error":""}`, "clip-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts := 0
			c := transport.Client{Base: "https://api.example", Token: "fixture", Transport: rt(func(r *http.Request) (*http.Response, error) {
				var data string
				switch {
				case r.Method == "POST" && r.URL.Path == "/v1/videos":
					posts++
					data = tc.create
				case r.Method == "GET" && r.URL.Path == "/v1/videos/"+tc.want:
					data = tc.poll
				case r.Method == "GET" && r.URL.Path == "/v1/videos/"+tc.want+"/content":
					data = "fixture"
				default:
					t.Fatalf("unexpected route %s", r.URL.Path)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
			})}
			a, err := New(p, c)
			if err != nil {
				t.Fatal(err)
			}
			r, err := a.Submit(t.Context(), job)
			if err != nil || r.Remote != tc.want {
				t.Fatalf("submit %q %v", r.Remote, err)
			}
			b, err := New(p, c)
			if err != nil {
				t.Fatal(err)
			}
			r, err = b.Poll(t.Context(), r.Remote)
			if err != nil || len(r.Files) != 1 || r.Files[0].ID != tc.want {
				t.Fatal("poll mismatch", err)
			}
			f, err := b.Fetch(t.Context(), r.Files[0])
			if err != nil {
				t.Fatal(err)
			}
			f.Close()
			if posts != 1 {
				t.Fatal("repeated submission")
			}
		})
	}
	for _, body := range []string{`{"id":"a","task_id":"different"}`, `{"id":"demo:a/b"}`, `{"id":"demo:x?query"}`, `{"id":"demo:."}`, `{"id":"a:b:c"}`, `{"task_id":"demo:%2F"}`, `{}`} {
		c := transport.Client{Base: "https://api.example", Token: "fixture", Transport: rt(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		a, _ := New(p, c)
		if _, err := a.Submit(t.Context(), job); !errors.Is(err, core.ErrUnknown) {
			t.Errorf("ambiguous reference accepted %s", body)
		}
	}
}

func TestVideoReceiptErrors(t *testing.T) {
	p := core.Profile{ID: "clip", Family: "openai", Revision: "1", Upstream: "clip", Operation: "video.generate", MIME: "video/mp4", MaxCount: 1, Durations: []int{4}}
	for _, tc := range []struct {
		body, prior string
		want        error
	}{
		{"{", "", ErrVideoResponse},
		{"{}", "", ErrVideoReference},
		{`{"id":"a","error":{"message":"failure"}}`, "", core.ErrRejected},
		{`{"id":"a","error":"failure"}`, "", core.ErrRejected},
		{`{"id":"a","task_id":"other:a","status":"completed"}`, "demo:a", core.ErrOutput},
		{`{"id":"a","task_id":"demo:b","status":"completed"}`, "demo:b", core.ErrOutput},
	} {
		c := transport.Client{Base: "https://api.example", Token: "fixture", Transport: rt(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		a, err := New(p, c)
		if err != nil {
			t.Fatal(err)
		}
		if tc.prior == "" {
			_, err = a.Submit(t.Context(), core.Job{Profile: p, Count: 1, Seconds: 4, Prompt: "demo"})
		} else {
			_, err = a.Poll(t.Context(), tc.prior)
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("got %v, want %v", err, tc.want)
		}
	}
}
