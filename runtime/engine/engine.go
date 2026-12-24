// Package engine is the shared execution boundary for embedded and standalone hosts.
// No retries of an uncertain submit are permitted.
package engine

import (
	"context"
	"errors"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"io"
	"time"
)

type Phase string

const (
	Submit   Phase = "submit"
	Poll     Phase = "poll"
	Transfer Phase = "transfer"
	Unknown  Phase = "unknown"
)

type Step struct {
	Next    Phase
	Ref     string
	Issues  map[int]string
	Failure string
}
type Save func(context.Context, int, io.Reader) error

// Advance obtains one remote outcome. The host durably fences each submit,
// persists the returned reference, and stages bytes privately before settlement.
func Advance(ctx context.Context, p core.Provider, j core.Job, phase Phase, ref string, save Save) (Step, error) {
	var r core.Result
	var err error
	switch phase {
	case Submit:
		r, err = p.Submit(ctx, j)
	case Poll:
		r, err = p.Poll(ctx, ref)
	case Transfer:
		r.Files = []core.Handle{{ID: ref}}
	case Unknown:
		v, ok := p.(core.Reconciler)
		if !ok {
			return Step{Next: Unknown}, core.ErrUnknown
		}
		r, err = v.Reconcile(ctx, ref)
	default:
		return Step{}, core.ErrRejected
	}
	if err != nil {
		switch {
		case errors.Is(err, core.ErrOutput):
			return Step{Failure: "invalid_output"}, nil
		case errors.Is(err, core.ErrRejected):
			return Step{Failure: "upstream_error"}, nil
		case phase == Submit || phase == Unknown:
			return Step{Next: Unknown}, core.ErrUnknown
		default:
			return Step{Next: phase, Ref: ref}, core.ErrRetry
		}
	}
	if r.Remote != "" {
		if len(r.Files) > 0 || len(r.Remote) > 256 || phase == Poll && r.Remote != ref {
			return Step{Failure: "invalid_output"}, nil
		}
		return Step{Next: Poll, Ref: r.Remote}, nil
	}
	if phase == Poll && len(r.Files) == 1 && r.Files[0].ID != "" && r.Files[0].Index == 0 && j.Count == 1 {
		return Step{Next: Transfer, Ref: r.Files[0].ID}, nil
	}
	s := Step{Issues: map[int]string{}}
	seen := map[int]bool{}
	for i, code := range r.Failed {
		if i < 0 || i >= j.Count {
			return Step{Failure: "invalid_output"}, nil
		}
		seen[i] = true
		s.Issues[i] = code
	}
	for _, h := range r.Files {
		if h.Index < 0 || h.Index >= j.Count || seen[h.Index] {
			return Step{Failure: "invalid_output"}, nil
		}
		seen[h.Index] = true
	}
	for _, h := range r.Files {
		e := acquire(ctx, p, h, save)
		if e != nil {
			if (phase == Transfer || phase == Poll) && errors.Is(e, core.ErrRetry) {
				return Step{Next: phase, Ref: ref}, core.ErrRetry
			}
			s.Issues[h.Index] = "invalid_output"
		}
	}
	for i := range j.Count {
		if !seen[i] {
			s.Issues[i] = "invalid_output"
		}
	}
	if len(s.Issues) == j.Count {
		s.Failure = "invalid_output"
	}
	return s, nil
}
func acquire(ctx context.Context, p core.Provider, h core.Handle, save Save) error {
	var stream io.ReadCloser
	var e error
	for i := range 3 {
		if i != 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i) * 250 * time.Millisecond):
			}
		}
		stream, e = p.Fetch(ctx, h)
		if !errors.Is(e, core.ErrRetry) {
			break
		}
	}
	if e != nil {
		return e
	}
	defer stream.Close()
	return save(ctx, h.Index, io.LimitReader(stream, core.MaxFile+1))
}
