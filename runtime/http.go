package runtime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Kev-API/open-media-generation-protocol/core"
	jcs "github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func parse(raw []byte) (r core.Request, p *problem) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return r, fail(400, "invalid_request")
	}
	for k, v := range fields {
		switch k {
		case "model", "operation", "metadata", "webhook":
		case "input", "parameters":
			if string(v) == "null" {
				return r, &problem{422, "invalid_input", "/" + k}
			}
		default:
			return r, fail(400, "invalid_request")
		}
		if string(v) == "null" {
			return r, fail(400, "invalid_request")
		}
	}
	var params map[string]any
	if b := fields["parameters"]; b != nil {
		if json.Unmarshal(b, &params) != nil {
			return r, &problem{422, "invalid_input", "/parameters"}
		}
		for k, v := range params {
			if _, ok := v.(float64); !ok || k != "count" && k != "duration_seconds" {
				return r, &problem{422, "invalid_input", "/parameters/" + k}
			}
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&r) != nil {
		return r, &problem{422, "invalid_input", "/input"}
	}
	if r.Model == "" || r.Operation == "" {
		return r, fail(400, "invalid_request")
	}
	return r, nil
}
func reply(w http.ResponseWriter, n int, v any) {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(n)
	json.NewEncoder(w).Encode(v)
}
func problemReply(w http.ResponseWriter, p *problem) {
	req := w.Header().Get("X-Request-ID")
	w.Header().Set("Content-Type", "application/problem+json")
	msg := strings.ReplaceAll(p.code, "_", " ")
	v := Object{"code": p.code, "type": "urn:omgp:problem:" + strings.ReplaceAll(p.code, "_", "-"), "status": p.status, "request_id": req, "instance": "urn:omgp:request:" + req, "title": msg, "detail": msg, "retryable": p.status >= 500}
	if p.param != "" {
		v["param"] = p.param
	}
	if p.status >= 500 {
		w.Header().Set("Retry-After", "2")
	}
	reply(w, p.status, v)
}
func waitPrefs(w http.ResponseWriter, r *http.Request) time.Duration {
	seconds := 0
	seen, async := false, false
	for part := range strings.SplitSeq(strings.Join(r.Header.Values("Prefer"), ","), ",") {
		v := strings.ToLower(strings.TrimSpace(part))
		if v == "respond-async" {
			async = true
		}
		if strings.HasPrefix(v, "wait=") && !seen {
			seen = true
			if n, e := strconv.ParseUint(strings.TrimPrefix(v, "wait="), 10, 64); e == nil {
				seconds = int(min(n, 120))
			}
		}
	}
	var prefs []string
	if async {
		prefs = append(prefs, "respond-async")
	}
	if seconds > 0 {
		prefs = append(prefs, fmt.Sprintf("wait=%d", seconds))
	}
	if len(prefs) > 0 {
		w.Header().Set("Preference-Applied", strings.Join(prefs, ", "))
	}
	return time.Duration(seconds) * time.Second
}

var keyPattern = regexp.MustCompile("^[A-Za-z0-9._-]{16,128}$")

func key(r *http.Request) string {
	k := r.Header.Get("Idempotency-Key")
	if len(r.Header.Values("Idempotency-Key")) != 1 || !keyPattern.MatchString(k) {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(k)))
}
func status(e error) *problem {
	if errors.Is(e, sql.ErrNoRows) {
		return fail(404, "not_found")
	}
	return internal()
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Request-ID", uid("req_"))
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Header.Get("OMGP-Version") != core.Version {
		problemReply(w, fail(400, "unsupported_version"))
		return
	}
	w.Header().Set("OMGP-Version", core.Version)
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	tenant := ""
	if ok && len(r.Header.Values("Authorization")) == 1 && s.Authorize != nil && token != "" {
		tenant = s.Authorize(token)
	}
	if tenant == "" {
		problemReply(w, fail(401, "unauthenticated"))
		return
	}
	if issue := s.route(w, r, tenant); issue != nil {
		problemReply(w, issue)
	}
}
func (s *Server) route(w http.ResponseWriter, r *http.Request, tenant string) *problem {
	ctx := r.Context()
	path := r.URL.Path
	method := r.Method
	if method == "GET" && strings.HasPrefix(path, "/v1/models/") && strings.HasSuffix(path, "/capabilities") {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/models/"), "/capabilities")
		p := s.Providers[id]
		if p == nil {
			return fail(404, "not_found")
		}
		reply(w, 200, Object{"model": id, "asset_upload": false, "operations": []Object{p.Describe().Capability("events")}})
		return nil
	}
	if method == "GET" && strings.HasPrefix(path, "/v1/assets/") {
		id, content := strings.CutSuffix(strings.TrimPrefix(path, "/v1/assets/"), "/content")
		if filepath.Base(id) != id {
			return fail(404, "not_found")
		}
		var b []byte
		var expired bool
		e := s.DB.QueryRowContext(ctx, `SELECT f.meta,f.expires<=now() FROM mg_file f JOIN mg_task t ON f.gen=t.id WHERE f.tenant=$1 AND f.id=$2 AND t.phase='done'`, tenant, id).Scan(&b, &expired)
		if e != nil {
			return status(e)
		}
		if expired {
			return fail(410, "asset_expired")
		}
		if !content {
			reply(w, 200, json.RawMessage(b))
			return nil
		}
		var m Object
		if json.Unmarshal(b, &m) != nil {
			return internal()
		}
		f, e := os.Open(filepath.Join(s.Root, id))
		if e != nil {
			return internal()
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || float64(info.Size()) != m["size_bytes"] {
			return internal()
		}
		w.Header().Set("Content-Type", m["mime_type"].(string))
		http.ServeContent(w, r, id, time.Time{}, f)
		return nil
	}
	const list = "/v1/generations"
	var g generation
	var e error
	var issue *problem
	code := 200
	switch {
	case method == "GET" && path == list:
		return s.list(w, r, tenant)
	case method == "POST" && path == list:
		if key(r) == "" {
			return fail(400, "invalid_request")
		}
		typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if typ != "application/json" {
			return fail(415, "unsupported_media_type")
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			return fail(413, "payload_too_large")
		}
		started := time.Now()
		canonical, err := jcs.Transform(raw)
		if err != nil || !utf8.Valid(raw) || !json.Valid(raw) || len(canonical) == 0 || canonical[0] != '{' {
			return fail(400, "invalid_request")
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(append([]byte(core.Version), canonical...)))
		g, issue = s.admit(ctx, tenant, key(r), hash, canonical)
		if issue != nil {
			return issue
		}
		until := started.Add(waitPrefs(w, r))
		for g.Finished == "" && time.Now().Before(until) {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(min(100*time.Millisecond, time.Until(until))):
			}
			g, e = s.lookup(ctx, tenant, g.ID)
			if e != nil {
				return internal()
			}
		}
		if g.Finished == "" {
			code = 202
		}
	case method == "GET" && path == list+"/by-key":
		if key(r) == "" {
			return fail(400, "invalid_request")
		}
		g, e = readView(s.DB.QueryRowContext(ctx, "SELECT view FROM mg_task WHERE tenant=$1 AND idem=$2", tenant, key(r)))
	case strings.HasPrefix(path, list+"/"):
		id, action, _ := strings.Cut(strings.TrimPrefix(path, list+"/"), "/")
		switch {
		case method == "POST" && action == "cancel":
			g, issue = s.cancel(ctx, tenant, id)
			if issue != nil {
				return issue
			}
			if g.Finished == "" {
				code = 202
			}
		case method == "GET" && (action == "" || action == "events"):
			g, e = s.lookup(ctx, tenant, id)
			if e == nil && action == "events" {
				return s.events(w, r, tenant, g)
			}
		default:
			return fail(404, "not_found")
		}
	default:
		return fail(404, "not_found")
	}
	if e != nil {
		return status(e)
	}
	if g.Finished == "" {
		w.Header().Set("Retry-After", "1")
	}
	w.Header().Set("Location", list+"/"+g.ID)
	reply(w, code, g)
	return nil
}
func (s *Server) list(w http.ResponseWriter, r *http.Request, tenant string) *problem {
	q := r.URL.Query()
	n := 20
	ctx := r.Context()
	if q.Has("limit") {
		n, _ = strconv.Atoi(q.Get("limit"))
		if n < 1 || n > 100 {
			return fail(400, "invalid_request")
		}
	}
	cursor := q.Get("cursor")
	if cursor != "" {
		if _, err := s.lookup(ctx, tenant, cursor); err != nil {
			return fail(400, "invalid_cursor")
		}
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT view FROM mg_task WHERE tenant=$1 AND ($2='' OR (created,id)<(SELECT created,id FROM mg_task WHERE tenant=$1 AND id=$2)) ORDER BY created DESC,id DESC LIMIT $3`, tenant, cursor, n+1)
	if e != nil {
		return internal()
	}
	defer rows.Close()
	data := []generation{}
	var next any
	for rows.Next() {
		var raw []byte
		var g generation
		if len(data) == n {
			next = data[n-1].ID
			break
		}
		if rows.Scan(&raw) != nil || json.Unmarshal(raw, &g) != nil {
			return internal()
		}
		data = append(data, g)
	}
	if rows.Err() != nil {
		return internal()
	}
	reply(w, 200, Object{"data": data, "next_cursor": next})
	return nil
}
func (s *Server) events(w http.ResponseWriter, r *http.Request, tenant string, g generation) *problem {
	id := r.Header.Get("Last-Event-ID")
	cursor := g.Revision - 1
	if id != "" {
		v, e := strconv.ParseUint(id, 10, 32)
		if e != nil || v > uint64(g.Revision) {
			return fail(400, "invalid_event_cursor")
		}
		cursor = int(v)
	}
	w.Header().Set("Content-Type", "text/event-stream")
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	last := time.Now()
	for {
		for cursor < g.Revision {
			v, e := readView(s.DB.QueryRowContext(ctx, "SELECT view FROM mg_revision WHERE gen=$1 AND revision=$2", g.ID, cursor+1))
			if e != nil {
				return nil
			}
			kind := "generation.updated"
			if id == "" {
				kind = "generation.snapshot"
				id = "sent"
			}
			cursor++
			data, _ := json.Marshal(Object{"specversion": "1.0", "type": kind, "subject": "generations/" + v.ID, "source": "omgp://gateway", "time": v.Updated, "id": fmt.Sprintf("evt_%s_%d", g.ID, cursor), "datacontenttype": "application/json", "data": Object{"revision": cursor, "generation": v}})
			fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", cursor, kind, data)
		}
		if time.Since(last) > 15*time.Second {
			fmt.Fprint(w, ": heartbeat\n\n")
			last = time.Now()
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if g.Finished != "" {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(500 * time.Millisecond):
		}
		next, e := s.lookup(ctx, tenant, g.ID)
		if e != nil {
			return nil
		}
		g = next
	}
}
