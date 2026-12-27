package runtime

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"image"
	"image/png"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type demo struct{ calls int }

func (*demo) Describe() core.Profile {
	return core.Profile{ID: "test", Family: "fixture", Revision: "1", Operation: "image.generate", Upstream: "test", MIME: "image/png", MaxCount: 2, Cancel: true}
}
func (*demo) Cancel(context.Context, string) (bool, error) { return true, nil }
func (d *demo) Submit(_ context.Context, j core.Job) (core.Result, error) {
	d.calls++
	if j.Prompt == "lost" {
		return core.Result{}, core.ErrUnknown
	}
	return core.Result{Files: []core.Handle{{Index: 0}}}, nil
}
func (*demo) Poll(context.Context, string) (core.Result, error) {
	return core.Result{}, core.ErrRejected
}
func (*demo) Fetch(context.Context, core.Handle) (io.ReadCloser, error) {
	var b bytes.Buffer
	err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 256, 256)))
	return io.NopCloser(&b), err
}
func TestRuntimePG(t *testing.T) {
	dsn := os.Getenv("OMGP_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a disposable PostgreSQL database")
	}
	ctx := t.Context()
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	schema := uid("test_")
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
	provider := &demo{}
	s, e := Open(ctx, u.String(), t.TempDir(), core.Registry{"test": provider})
	if e != nil {
		t.Fatal(e)
	}
	defer s.DB.Close()
	s.Authorize = func(token string) string { return token }
	const body = `{"model":"test","operation":"image.generate","input":[{"type":"text","role":"prompt","text":"blue"}],"parameters":{"count":2}}`
	call := func(user, method, path, key, b string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(b))
		r.Header.Set("OMGP-Version", core.Version)
		r.Header.Set("Authorization", "Bearer "+user)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	const base = "/v1/generations"
	const once = "regression-first-key"
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	for range 8 {
		wg.Go(func() {
			w := call("user", "POST", base, once, body)
			if w.Code != 202 {
				t.Error(w.Code, w.Body.String())
			}
			ids <- w.Header().Get("Location")
		})
	}
	wg.Wait()
	close(ids)
	path := <-ids
	for got := range ids {
		if path == "" || got != path {
			t.Fatal("double admission")
		}
	}
	if call("user", "POST", base, once, "{}").Code != 409 {
		t.Fatal("conflict")
	}
	if call("other", "GET", path, "", "").Code != 404 {
		t.Fatal("cross tenant")
	}
	if e = s.Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	tick := func() {
		if ok, err := s.Tick(ctx); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	tick()
	w := call("user", "GET", path, "", "")
	var g generation
	if json.Unmarshal(w.Body.Bytes(), &g) != nil || g.Status != "partial" || len(g.Outputs) != 1 || len(g.Issues) != 1 || g.Usage["image_count"] != float64(1) {
		t.Fatal(w.Body.String())
	}
	content := "/v1/assets/" + g.Outputs[0]["id"].(string) + "/content"
	if call("other", "GET", content, "", "").Code != 404 || call("user", "GET", content, "", "").Code != 200 {
		t.Fatal("download")
	}
	if w = call("user", "GET", path+"/events", "", ""); !strings.Contains(w.Body.String(), "generation.snapshot") {
		t.Fatal(w.Body.String())
	}
	if w = call("user", "POST", path+"/cancel", "", ""); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var n int
	if e = s.DB.QueryRow("SELECT count(*) FROM mg_notice WHERE gen=$1", g.ID).Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	queued := call("user", "POST", base, "regression-queued-key", body)
	if w = call("user", "POST", queued.Header().Get("Location")+"/cancel", "", ""); !strings.Contains(w.Body.String(), "cancelled") {
		t.Fatal(w.Body.String())
	}
	lost := call("user", "POST", base, "regression-lost-key", strings.Replace(body, "blue", "lost", 1))
	tick()
	if _, e = s.DB.Exec("UPDATE mg_task SET due=now() WHERE phase='unknown'"); e != nil {
		t.Fatal(e)
	}
	tick()
	if _, e = s.DB.Exec("UPDATE mg_task SET deadline=now()-interval '1 second' WHERE phase='unknown'"); e != nil {
		t.Fatal(e)
	}
	tick()
	w = call("user", "GET", lost.Header().Get("Location"), "", "")
	if !strings.Contains(w.Body.String(), "execution_timeout") || provider.calls != 2 {
		t.Fatal(w.Body.String(), provider.calls)
	}
	if _, e = s.DB.Exec("UPDATE mg_file SET expires=now()-interval '1 minute'"); e != nil {
		t.Fatal(e)
	}
	if call("user", "GET", content, "", "").Code != 410 {
		t.Fatal("expiry")
	}
	if e = s.cleanup(ctx); e != nil {
		t.Fatal(e)
	}
	s.MaxActive = 0
	if call("user", "POST", base, "regression-quota-key", body).Code != 422 {
		t.Fatal("quota")
	}
	s.MaxActive = 1
	s.Deadline = time.Minute
	if call("user", "POST", base, "regression-crash-key", body).Code != 202 {
		t.Fatal("create")
	}
	l, e := s.claim(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.DB.Exec("UPDATE mg_task SET due=now() WHERE id=$1", l.g.ID); e != nil {
		t.Fatal(e)
	}
	tick()
	if provider.calls != 2 {
		t.Fatal("re-dispatch after lease expiry")
	}
}
