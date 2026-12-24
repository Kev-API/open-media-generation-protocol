package alibaba

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/core/providertest"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mock func(*http.Request) (*http.Response, error)

func (f mock) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestWan(t *testing.T) {
	for _, video := range []bool{false, true} {
		p := core.Profile{ID: "wan", Upstream: "wanx-v1", Family: "wan", Revision: "1", Operation: "image.generate", MaxCount: 1, MIME: "image/png"}
		req := core.Request{Model: p.ID, Input: []core.Input{{Type: "text", Role: "prompt", Text: "a blue sky"}}}
		if video {
			p.MIME = "video/mp4"
			p.Operation = "video.generate"
			p.Upstream = "wan3.0-video"
			p.FirstFrame = true
			p.Durations = []int{5}
			req.Input = append([]core.Input{{Type: "image", Role: "first_frame", Asset: "asset_start"}}, req.Input...)
		}
		req.Operation = p.Operation
		calls := 0
		c := transport.Client{Base: "https://workspace.cn-beijing.maas.aliyuncs.com", Token: "offline", FileHosts: []string{"files.example"}, Transport: mock(func(r *http.Request) (*http.Response, error) {
			calls++
			body := "offline"
			switch calls {
			case 1:
				if r.Header.Get("X-DashScope-Async") != "enable" || r.Header.Get("Authorization") != "Bearer offline" || r.URL.Host != "workspace.cn-beijing.maas.aliyuncs.com" {
					t.Fatal("headers or region")
				}
				var payload core.Object
				if json.NewDecoder(r.Body).Decode(&payload) != nil {
					t.Fatal("payload")
				}
				if video {
					media := payload["input"].(core.Object)["media"].([]any)[0].(core.Object)
					if media["type"] != "first_frame" || !strings.HasPrefix(media["url"].(string), "data:image/png;base64,") {
						t.Fatal("media")
					}
				}
				body = `{"output":{"task_id":"job1"}}`
			case 2:
				if r.URL.Path != "/api/v1/tasks/job1" {
					t.Fatal("path")
				}
				body = `{"output":{"task_id":"job1","task_status":"SUCCEEDED","results":[{"url":"https://files.example/image"}],"video_url":"https://files.example/video"}}`
			case 3:
				if r.Header.Get("Authorization") != "" {
					t.Fatal("credential leaked")
				}
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		w, e := New(p, c)
		if e != nil {
			t.Fatal(e)
		}
		providertest.Check(t, w, req)
		j, _ := p.Validate(req)
		if video {
			if _, err := w.Submit(t.Context(), j); err == nil || calls != 0 {
				t.Fatal("missing first frame")
			}
			j.Resolve = func(context.Context, string) ([]byte, error) {
				var b bytes.Buffer
				err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 256, 256)))
				return b.Bytes(), err
			}
		}
		r, e := w.Submit(t.Context(), j)
		if e != nil {
			t.Fatal(e)
		}
		r, e = w.Poll(t.Context(), r.Remote)
		if e != nil || len(r.Files) != 1 {
			t.Fatal(e)
		}
		b, e := w.Fetch(t.Context(), r.Files[0])
		if e != nil {
			t.Fatal(e)
		}
		b.Close()
		if calls != 3 {
			t.Fatal(calls)
		}
	}
}
