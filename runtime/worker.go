package runtime

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/runtime/engine"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"
)

type task struct {
	g           generation
	tenant, ref string
	phase       engine.Phase
	epoch       int64
	job         core.Job
	expired     bool
}

const readTask = `SELECT tenant,view,job,phase,ref,epoch,deadline<=clock_timestamp() FROM mg_task `

func load(row *sql.Row) (t task, e error) {
	var v, j []byte
	e = row.Scan(&t.tenant, &v, &j, &t.phase, &t.ref, &t.epoch, &t.expired)
	if e == nil {
		e = json.Unmarshal(v, &t.g)
	}
	if e == nil {
		e = json.Unmarshal(j, &t.job)
	}
	return
}
func (s *Server) claim(ctx context.Context, phases ...engine.Phase) (task, error) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return task{}, e
	}
	defer tx.Rollback()
	filter := ""
	if len(phases) > 0 {
		switch phases[0] {
		case engine.Submit:
			filter = "AND phase='submit' AND deadline>now()"
		case engine.Poll:
			filter = "AND phase IN ('poll','unknown') AND deadline>now()"
		case engine.Transfer:
			filter = "AND phase='transfer' AND deadline>now()"
		default:
			filter = "AND (deadline<=now() OR phase='stop')"
		}
	}
	t, e := load(tx.QueryRowContext(ctx, readTask+`WHERE phase<>'done' AND (due<=now() OR deadline<=now())
 `+filter+` ORDER BY LEAST(deadline,due) LIMIT 1 FOR UPDATE SKIP LOCKED`))
	if e != nil {
		return t, e
	}
	t.epoch++
	next := t.phase
	delay := 180
	if next == engine.Submit {
		next = engine.Unknown
		if !t.expired {
			t.g.Status = "running"
			t.g.Updated = stamp(time.Now())
			t.g.Revision++
			if e = saveRevision(ctx, tx, t.g); e != nil {
				return t, e
			}
		}
	}
	if t.expired {
		delay = 1
	}
	_, e = tx.ExecContext(ctx, `UPDATE mg_task SET epoch=$2,phase=$3,due=clock_timestamp()+$4*interval '1 second',view=$5 WHERE id=$1`, t.g.ID, t.epoch, next, delay, t.g)
	if e != nil {
		return t, e
	}
	return t, tx.Commit()
}
func (s *Server) Tick(ctx context.Context) (bool, error) { return s.tick(ctx) }
func (s *Server) tick(ctx context.Context, phases ...engine.Phase) (bool, error) {
	t, e := s.claim(ctx, phases...)
	if errors.Is(e, sql.ErrNoRows) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if t.expired {
		return true, s.finish(ctx, t, engine.Step{Failure: "execution_timeout"})
	}
	if t.phase == "stop" {
		return true, s.finish(ctx, t, engine.Step{Failure: "item_cancelled"})
	}
	p := s.Providers[t.g.Model]
	if p == nil || !reflect.DeepEqual(t.job.Profile, p.Describe()) {
		return true, errors.New("pinned provider unavailable")
	}
	t.job.Resolve = func(ctx context.Context, id string) ([]byte, error) {
		if id != t.job.Source || id == "" || filepath.Base(id) != id {
			return nil, core.ErrRejected
		}
		var ok bool
		if e := s.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM mg_file WHERE id=$1 AND tenant=$2)", id, t.tenant).Scan(&ok); e != nil || !ok {
			return nil, core.ErrRejected
		}
		return os.ReadFile(filepath.Join(s.Root, id))
	}
	var staged int
	if e = s.DB.QueryRowContext(ctx, "SELECT count(*) FROM mg_file WHERE gen=$1", t.g.ID).Scan(&staged); e != nil {
		return true, e
	}
	if staged == t.job.Count {
		return true, s.finish(ctx, t, engine.Step{})
	}
	if t.g.Cancel {
		if c, ok := p.(core.Canceller); ok && t.ref != "" {
			if stopped, err := c.Cancel(ctx, t.ref); err == nil && stopped {
				return true, s.finish(ctx, t, engine.Step{Failure: "item_cancelled"})
			}
		}
	}
	end, _ := time.Parse(time.RFC3339Nano, t.g.Deadline)
	work, stop := context.WithDeadline(ctx, end)
	defer stop()
	step, e := engine.Advance(work, p, t.job, t.phase, t.ref, func(c context.Context, i int, r io.Reader) error { return s.stage(c, t, i, r) })
	if e != nil && step.Next == "" {
		return true, e
	}
	if step.Next == "" {
		return true, s.finish(ctx, t, step)
	}
	delay := s.PollDelay
	if step.Next == engine.Unknown {
		delay = 30 * time.Second
	}
	if step.Next == engine.Transfer && e == nil {
		delay = 0
	}
	_, e = s.DB.ExecContext(ctx, `UPDATE mg_task SET phase=$1,ref=$2,due=clock_timestamp()+$3*interval '1 millisecond'
 WHERE id=$4 AND epoch=$5 AND phase<>'done'`, step.Next, step.Ref, delay.Milliseconds(), t.g.ID, t.epoch)
	return true, e
}
func issue(code string) Object {
	return Object{"type": "urn:omgp:problem:" + strings.ReplaceAll(code, "_", "-"), "code": code, "message": strings.ReplaceAll(code, "_", " ")}
}
func (s *Server) finish(ctx context.Context, claimed task, step engine.Step) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	t, e := load(tx.QueryRowContext(ctx, readTask+"WHERE id=$1 FOR UPDATE", claimed.g.ID))
	if e != nil {
		return e
	}
	if t.epoch != claimed.epoch || t.phase == "done" {
		return nil
	}
	if t.expired {
		step.Failure = "execution_timeout"
	}
	rows, e := tx.QueryContext(ctx, "SELECT pos,meta FROM mg_file WHERE gen=$1 ORDER BY pos", t.g.ID)
	if e != nil {
		return e
	}
	defer rows.Close()
	outputs := map[int]Object{}
	for rows.Next() {
		var i int
		var raw []byte
		var m Object
		if e = rows.Scan(&i, &raw); e != nil {
			return e
		}
		if e = json.Unmarshal(raw, &m); e != nil {
			return e
		}
		m["index"] = i
		m["role"] = "primary"
		for _, k := range []string{"created_at", "expires_at", "object", "size_bytes"} {
			delete(m, k)
		}
		outputs[i] = m
	}
	if e = rows.Err(); e != nil {
		return e
	}
	g := t.g
	g.Status = "succeeded"
	g.Revision++
	g.Updated = stamp(time.Now())
	g.Finished = g.Updated
	kind := core.Kind(g.Operation)
	unit := kind + "_seconds"
	if kind == "image" {
		unit = "image_count"
	}
	var amount int64
	for i := range t.job.Count {
		if f := outputs[i]; f != nil {
			g.Outputs = append(g.Outputs, f)
			if kind == "image" {
				amount += 1000000
			} else {
				amount += int64(f["duration_seconds"].(float64)*1000000 + 0.5)
			}
		} else {
			reason := step.Failure
			if reason == "" {
				reason = step.Issues[i]
			}
			if reason == "" {
				reason = "invalid_output"
			}
			g.Issues = append(g.Issues, Object{"index": i, "error": issue(reason)})
		}
	}
	g.Usage = Object{unit: float64(amount) / 1000000}
	if len(g.Outputs) == 0 {
		if step.Failure == "item_cancelled" {
			g.Status = "cancelled"
			g.Issues = nil
		} else {
			g.Status = "failed"
			if step.Failure == "" {
				step.Failure = "invalid_output"
			}
			g.Error = issue(step.Failure)
		}
	} else if len(g.Issues) > 0 {
		g.Status = "partial"
	}
	_, e = tx.ExecContext(ctx, "UPDATE mg_task SET phase='done',view=$1 WHERE id=$2", g, g.ID)
	if e != nil {
		return e
	}
	if e = saveRevision(ctx, tx, g); e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO mg_notice VALUES($1,$2,$3)", g.ID, "evt_"+g.ID, Object{"generation_id": g.ID, "revision": g.Revision, "status": g.Status})
	if e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Server) cancel(ctx context.Context, tenant, id string) (generation, *problem) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return generation{}, internal()
	}
	defer tx.Rollback()
	t, e := load(tx.QueryRowContext(ctx, readTask+"WHERE tenant=$1 AND id=$2 FOR UPDATE", tenant, id))
	if errors.Is(e, sql.ErrNoRows) {
		return generation{}, fail(404, "not_found")
	}
	if e != nil {
		return generation{}, internal()
	}
	g := t.g
	if g.Finished != "" || g.Cancel {
		return g, nil
	}
	if !t.job.Profile.Cancel {
		return g, fail(422, "unsupported_feature")
	}
	// Lock out queued claims before finalizing. A crash after this commit
	// leaves a distinct cancel-only work item, never another submit.
	g.Cancel = true
	g.Revision++
	g.Updated = stamp(time.Now())
	if t.phase == engine.Submit {
		t.phase = "stop"
	}
	if _, e = tx.ExecContext(ctx, "UPDATE mg_task SET phase=$1,view=$2 WHERE id=$3", t.phase, g, g.ID); e != nil || saveRevision(ctx, tx, g) != nil || tx.Commit() != nil {
		return g, internal()
	}
	if t.phase == "stop" {
		if s.finish(ctx, t, engine.Step{Failure: "item_cancelled"}) != nil {
			return g, internal()
		}
		g, e = s.lookup(ctx, tenant, id)
		if e != nil {
			return g, internal()
		}
	}
	return g, nil
}
func (s *Server) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for _, phase := range []engine.Phase{engine.Submit, engine.Poll, engine.Transfer, "expiry"} {
		wg.Go(func() {
			for ctx.Err() == nil {
				found, e := s.tick(ctx, phase)
				if e != nil && ctx.Err() == nil {
					log.Print("worker step deferred")
				}
				if !found || e != nil {
					select {
					case <-ctx.Done():
						return
					case <-time.After(150 * time.Millisecond):
					}
				}
			}
		})
	}
	defer wg.Wait()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if e := s.cleanup(ctx); e != nil {
				log.Print("expiry cleanup deferred")
			}
		}
	}
}
