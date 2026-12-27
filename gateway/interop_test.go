package main

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/alibaba"
	"github.com/Kev-API/open-media-generation-protocol/providers/minimax"
	"github.com/Kev-API/open-media-generation-protocol/providers/openai"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"github.com/Kev-API/open-media-generation-protocol/runtime"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

type offline func(*http.Request) (*http.Response, error)

func (f offline) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestControlledInterop(t *testing.T) {
	movie, dsn := os.Getenv("OMGP_TEST_MP4"), os.Getenv("OMGP_DATABASE_URL")
	if movie == "" || dsn == "" {
		t.Skip("set OMGP_TEST_MP4 and a disposable OMGP_DATABASE_URL")
	}
	mp4, e := os.ReadFile(movie)
	if e != nil {
		t.Fatal(e)
	}
	var pngFile bytes.Buffer
	if e = png.Encode(&pngFile, image.NewGray(image.Rect(0, 0, 256, 256))); e != nil {
		t.Fatal(e)
	}
	encoded := base64.StdEncoding.EncodeToString(pngFile.Bytes())
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var suffix [8]byte
	rand.Read(suffix[:])
	schema := "interop_" + hex.EncodeToString(suffix[:])
	if _, e = db.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	defer db.Exec("DROP SCHEMA " + schema + " CASCADE")
	u, e := url.Parse(dsn)
	if e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	calls := map[string]int{}
	tr := offline(func(r *http.Request) (*http.Response, error) {
		path := r.URL.Path
		if r.URL.Host == "files.example" {
			if r.Header.Get("Authorization") != "" {
				t.Fatal("file request had bearer credential")
			}
		} else if r.Header.Get("Authorization") != "Bearer local" {
			t.Fatal("missing control authentication")
		}
		calls[path]++
		var b []byte
		switch path {
		case "/v1/images/generations":
			b = []byte(`{"data":{"b64_json":"` + encoded + `"}}`)
		case "/api/v1/services/aigc/text2image/image-synthesis":
			b = []byte(`{"output":{"task_id":"image-job"}}`)
		case "/api/v1/tasks/image-job":
			b = []byte(`{"output":{"task_id":"image-job","task_status":"SUCCEEDED","results":[{"url":"https://files.example/image"}]}}`)
		case "/image":
			b = pngFile.Bytes()
		case "/api/v1/services/aigc/video-generation/video-synthesis":
			var envelope struct {
				Input struct{ Media []struct{ Type, URL string } }
			}
			if json.NewDecoder(r.Body).Decode(&envelope) != nil || len(envelope.Input.Media) != 1 || envelope.Input.Media[0].Type != "first_frame" || envelope.Input.Media[0].URL != "data:image/png;base64,"+encoded {
				t.Fatal("frame identity")
			}
			b = []byte(`{"output":{"task_id":"video-job"}}`)
		case "/api/v1/tasks/video-job":
			b = []byte(`{"output":{"task_id":"video-job","task_status":"SUCCEEDED","video_url":"https://files.example/video"}}`)
		case "/v2/video_generation":
			b = []byte(`{"task_id":"h3-job"}`)
		case "/v2/query/video_generation/h3-job":
			b = []byte(`{"task":{"id":"h3-job","model":"MiniMax-H3","status":"succeeded","content":{"url":"https://files.example/movie"}}}`)
		case "/movie", "/video":
			b = mp4
		default:
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})
	c := transport.Client{Base: "https://a.example", Token: "local", Transport: tr}
	profiles := core.Registry{}
	p := core.Profile{ID: "image-a", Family: "openai", Revision: "1", Operation: "image.generate", Upstream: "one", MIME: "image/png", MaxCount: 1}
	a, e := openai.New(p, c)
	if e != nil || profiles.Register(a) != nil {
		t.Fatal("image A")
	}
	c.Base = "https://b.example"
	p.ID = "image-b"
	p.Family = "wan"
	p.Upstream = "wanx-v1"
	b, e := alibaba.New(p, c)
	if e != nil || profiles.Register(b) != nil {
		t.Fatal("image B")
	}
	p.ID = "video-b"
	p.Upstream = "wan3.0-video"
	p.MIME = "video/mp4"
	p.Operation = "video.generate"
	p.Durations = []int{5}
	p.FirstFrame = true
	v, e := alibaba.New(p, c)
	if e != nil || profiles.Register(v) != nil {
		t.Fatal("video B")
	}
	p.ID, p.Upstream, p.Family, p.FirstFrame = "video-c", "MiniMax-H3", "minimax", false
	h3, e := minimax.New(p, c)
	if e != nil || profiles.Register(h3) != nil {
		t.Fatal("video C")
	}
	root := t.TempDir()
	ctx := t.Context()
	start := func() *runtime.Server {
		s, e := runtime.Open(ctx, u.String(), root, profiles)
		if e != nil {
			t.Fatal(e)
		}
		s.Authorize = func(token string) string { return token }
		s.PollDelay = 0
		t.Cleanup(func() { s.DB.Close() })
		return s
	}
	s := start()
	request := func(tenant, path, body, key string, want int) []byte {
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tenant)
		req.Header.Set("OMGP-Version", core.Version)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "offline-interop-"+key)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatal(path, rec.Code, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	const jobs = "/v1/generations"
	var frame string
	for _, id := range []string{"image-a", "image-b", "video-b", "video-c"} {
		body := `{"model":"` + id + `","operation":"image.generate","input":[{"type":"text","role":"prompt","text":"grid"}]}`
		expected := pngFile.Bytes()
		if id == "video-c" {
			body = `{"model":"video-c","operation":"video.generate","input":[{"type":"text","role":"prompt","text":"pan"}]}`
			expected = mp4
		}
		if id == "video-b" {
			body = `{"model":"video-b","operation":"video.generate","input":[{"type":"image","role":"first_frame","asset_id":"` + frame + `"},{"type":"text","role":"prompt","text":"pan"}]}`
			request("other", jobs, body, id, 422)
			expected = mp4
		}
		request("one", jobs, body, id, 202)
		if ok, e := s.Tick(ctx); e != nil || !ok {
			t.Fatal(id, e)
		}
		if id != "image-a" {
			s.DB.Close()
			s = start()
			if ok, e := s.Tick(ctx); e != nil || !ok {
				t.Fatal(id, e)
			}
		}
		var result struct {
			Status  string
			Outputs []struct{ ID string }
			Usage   map[string]float64
		}
		if json.Unmarshal(request("one", jobs+"/by-key", "", id, 200), &result) != nil || result.Status != "succeeded" || len(result.Outputs) != 1 {
			t.Fatal(id, result)
		}
		if id == "image-a" {
			frame = result.Outputs[0].ID
		}
		if strings.HasPrefix(id, "video-") && result.Usage["video_seconds"] != 5 {
			t.Fatal(result.Usage)
		}
		if !bytes.Equal(request("one", "/v1/assets/"+result.Outputs[0].ID+"/content", "", id, 200), expected) {
			t.Fatal("different media bytes")
		}
	}
	if len(calls) != 10 {
		t.Fatal(calls)
	}
	for path, n := range calls {
		if n != 1 {
			t.Fatal(path, n)
		}
	}
}
