// Package runtime implements a PostgreSQL-backed OMGP service.
package runtime

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Kev-API/open-media-generation-protocol/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"path/filepath"
	"time"
)

type Object = map[string]any
type Server struct {
	DB                       *sql.DB
	Root                     string
	Providers                core.Registry
	Authorize                func(string) string
	MaxActive                int
	TTL, Deadline, PollDelay time.Duration
}

func Open(ctx context.Context, dsn, root string, providers core.Registry) (*Server, error) {
	if root == "" || dsn == "" || len(providers) == 0 {
		return nil, errors.New("missing storage or models")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	r, e := filepath.EvalSymlinks(root)
	if e != nil {
		return nil, e
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(8)
	s := &Server{DB: db, Root: r, Providers: providers, MaxActive: 32, TTL: 30 * 24 * time.Hour, Deadline: 20 * time.Minute, PollDelay: 2 * time.Second}
	if e = s.Migrate(ctx); e != nil {
		db.Close()
		return nil, e
	}
	return s, nil
}
func (s *Server) Migrate(ctx context.Context) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	_, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(8801201);
 CREATE TABLE IF NOT EXISTS mg_task (
 id text PRIMARY KEY, tenant text NOT NULL, idem text NOT NULL, fingerprint text NOT NULL, job jsonb NOT NULL,
 view jsonb NOT NULL, phase text NOT NULL, ref text NOT NULL DEFAULT '',epoch bigint NOT NULL DEFAULT 0,
 created timestamptz NOT NULL DEFAULT clock_timestamp(),due timestamptz NOT NULL DEFAULT clock_timestamp(), deadline timestamptz NOT NULL, UNIQUE(tenant,idem));
 CREATE INDEX IF NOT EXISTS mg_ready ON mg_task(due) WHERE phase<>'done';
 CREATE INDEX IF NOT EXISTS mg_history ON mg_task(tenant,created DESC,id DESC);
 CREATE TABLE IF NOT EXISTS mg_file(id text PRIMARY KEY,tenant text NOT NULL, gen text, pos integer, meta jsonb NOT NULL, expires timestamptz NOT NULL, UNIQUE(gen,pos));
 ALTER TABLE mg_file ADD COLUMN IF NOT EXISTS removed boolean NOT NULL DEFAULT false;
 CREATE TABLE IF NOT EXISTS mg_revision(gen text NOT NULL, revision bigint NOT NULL, view jsonb NOT NULL, PRIMARY KEY(gen,revision));
 CREATE TABLE IF NOT EXISTS mg_notice(gen text PRIMARY KEY, event text UNIQUE NOT NULL, payload jsonb NOT NULL);
 `)
	if e != nil {
		return e
	}
	return tx.Commit()
}
func uid(prefix string) string {
	var b [16]byte
	rand.Read(b[:])
	return prefix + hex.EncodeToString(b[:])
}
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

type generation struct {
	ID        string             `json:"id"`
	Object    string             `json:"object"`
	Model     string             `json:"model"`
	Operation string             `json:"operation"`
	Status    string             `json:"status"`
	Revision  int                `json:"revision"`
	Created   string             `json:"created_at"`
	Updated   string             `json:"updated_at"`
	Deadline  string             `json:"deadline_at"`
	Finished  string             `json:"finished_at,omitempty"`
	Metadata  *map[string]string `json:"metadata,omitempty"`
	Outputs   []Object           `json:"outputs"`
	Issues    []Object           `json:"item_errors,omitempty"`
	Error     Object             `json:"error,omitempty"`
	Usage     Object             `json:"usage,omitempty"`
	Cancel    bool               `json:"cancel_requested,omitempty"`
}
type problem struct {
	status      int
	code, param string
}

func fail(code int, name string) *problem { return &problem{code, name, ""} }
func internal() *problem                  { return fail(503, "service_unavailable") }
func readView(row *sql.Row) (g generation, e error) {
	var raw []byte
	if e = row.Scan(&raw); e == nil {
		e = json.Unmarshal(raw, &g)
	}
	return
}
func saveRevision(ctx context.Context, tx *sql.Tx, g generation) error {
	_, e := tx.ExecContext(ctx, "INSERT INTO mg_revision VALUES ($1,$2,$3)", g.ID, g.Revision, g)
	return e
}
func (s *Server) lookup(ctx context.Context, tenant, id string) (generation, error) {
	return readView(s.DB.QueryRowContext(ctx, "SELECT view FROM mg_task WHERE tenant=$1 AND id=$2", tenant, id))
}
func (s *Server) admit(ctx context.Context, tenant, key, fingerprint string, raw []byte) (generation, *problem) {
	var g generation
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return g, internal()
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", tenant); e != nil {
		return g, internal()
	}
	var prior string
	var b []byte
	e = tx.QueryRowContext(ctx, "SELECT fingerprint,view FROM mg_task WHERE tenant=$1 AND idem=$2", tenant, key).Scan(&prior, &b)
	if e == nil {
		if prior != fingerprint {
			return g, fail(409, "idempotency_conflict")
		}
		if json.Unmarshal(b, &g) != nil {
			return g, internal()
		}
		return g, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return g, internal()
	}
	r, issue := parse(raw)
	if issue != nil {
		return g, issue
	}
	provider := s.Providers[r.Model]
	if provider == nil {
		return g, fail(404, "not_found")
	}
	p := provider.Describe()
	if r.Operation != p.Operation || r.Webhook != nil {
		return g, fail(422, "unsupported_feature")
	}
	job, path := p.Validate(r)
	if path != "" {
		return g, &problem{422, "invalid_input", path}
	}
	if job.Source != "" {
		var kind string
		if e = tx.QueryRowContext(ctx, `SELECT f.meta->>'type' FROM mg_file f LEFT JOIN mg_task t ON t.id=f.gen
  WHERE f.tenant=$1 AND f.id=$2 AND f.expires>now() AND (f.gen IS NULL OR t.phase='done') FOR SHARE OF f`, tenant, job.Source).Scan(&kind); e != nil || kind != r.Input[0].Type {
			return g, &problem{422, "invalid_input", "/input/0/asset_id"}
		}
	}
	var n int
	if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM mg_task WHERE tenant=$1 AND phase<>'done'", tenant).Scan(&n); e != nil {
		return g, internal()
	}
	if n >= s.MaxActive {
		return g, fail(422, "quota_exceeded")
	}
	now := time.Now().UTC()
	end := now.Add(s.Deadline)
	g = generation{ID: uid("gen_"), Object: "generation", Model: p.ID, Operation: p.Operation, Status: "queued", Revision: 1, Created: stamp(now), Updated: stamp(now), Deadline: stamp(end), Outputs: []Object{}}
	if r.Metadata != nil {
		g.Metadata = &r.Metadata
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO mg_task(id,tenant,idem,fingerprint,job,view,phase,deadline) VALUES($1,$2,$3,$4,$5,$6,'submit',$7)`, g.ID, tenant, key, fingerprint, job, g, end)
	if e != nil || saveRevision(ctx, tx, g) != nil {
		return g, internal()
	}
	if tx.Commit() != nil {
		return g, fail(503, "admission_unknown")
	}
	return g, nil
}
func (s *Server) cleanup(ctx context.Context) error {
	rows, e := s.DB.QueryContext(ctx, `SELECT id FROM mg_file f WHERE NOT removed AND expires<=now() AND NOT EXISTS (SELECT 1 FROM mg_task t WHERE phase<>'done' AND (t.job->>'Source'=f.id OR t.id=f.gen)) LIMIT 128`)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return e
		}
		if filepath.Base(id) != id {
			return fmt.Errorf("invalid file identity")
		}
		if e = os.Remove(filepath.Join(s.Root, id)); e != nil && !os.IsNotExist(e) {
			return e
		}
		if _, e = s.DB.ExecContext(ctx, "UPDATE mg_file SET removed=true WHERE id=$1 AND expires<=now() AND NOT EXISTS (SELECT 1 FROM mg_task WHERE phase<>'done' AND job->>'Source'=$1)", id); e != nil {
			return e
		}
	}
	return rows.Err()
}
