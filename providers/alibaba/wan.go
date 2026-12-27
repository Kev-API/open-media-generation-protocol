// Package alibaba implements DashScope text-to-image and Wan first-frame video.
package alibaba

import (
	"bytes"
	"context"
	"encoding/base64"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"image/png"
	"io"
	"slices"
	"strings"
)

type Wan struct {
	p core.Profile
	c transport.Client
}

func New(p core.Profile, c transport.Client) (*Wan, error) {
	if p.Check() != nil || p.Family != "wan" || p.Revision != "1" || p.MaxCount != 1 || p.Cancel || c.Check() != nil {
		return nil, core.ErrRejected
	}
	switch p.Operation {
	case "image.generate":
		if p.MIME != "image/png" {
			return nil, core.ErrRejected
		}
	case "video.generate":
		if !p.FirstFrame || p.MIME != "video/mp4" || len(p.Durations) == 0 {
			return nil, core.ErrRejected
		}
		for _, n := range p.Durations {
			if n < 2 || n > 30 {
				return nil, core.ErrRejected
			}
		}
	default:
		return nil, core.ErrRejected
	}
	p.Durations = slices.Clone(p.Durations)
	return &Wan{p, c}, nil
}
func (w *Wan) Describe() core.Profile { p := w.p; p.Durations = slices.Clone(p.Durations); return p }

// FirstFrame checks the subset accepted by this profile before billable submission.
func FirstFrame(b []byte) error {
	if len(b) > 20<<20 {
		return core.ErrRejected
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	x, y := cfg.Width, cfg.Height
	if e != nil || min(x, y) < 240 || max(x, y) > 8000 || max(x, y) > 8*min(x, y) || x*y > 12000000 {
		return core.ErrRejected
	}
	im, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return core.ErrRejected
	}
	if a, ok := im.(interface{ Opaque() bool }); !ok || !a.Opaque() {
		return core.ErrRejected
	}
	return nil
}

type response struct {
	Code   string
	Output struct {
		ID      string `json:"task_id"`
		State   string `json:"task_status"`
		Video   string `json:"video_url"`
		Results []struct{ URL, Code string }
	}
}

func (w *Wan) Submit(ctx context.Context, j core.Job) (core.Result, error) {
	var empty core.Result
	if j.Profile.ID != w.p.ID || j.Count != 1 || j.Prompt == "" {
		return empty, core.ErrRejected
	}
	path := "/api/v1/services/aigc/text2image/image-synthesis"
	in := core.Object{"prompt": j.Prompt}
	params := core.Object{"n": 1, "size": "1024*1024"}
	if w.p.FirstFrame {
		if j.Resolve == nil || j.Source == "" || !slices.Contains(w.p.Durations, j.Seconds) {
			return empty, core.ErrRejected
		}
		b, e := j.Resolve(ctx, j.Source)
		if e != nil || FirstFrame(b) != nil {
			return empty, core.ErrRejected
		}
		in["media"] = []core.Object{{"type": "first_frame", "url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)}}
		params = core.Object{"duration": j.Seconds, "resolution": "720P", "audio": false}
		path = "/api/v1/services/aigc/video-generation/video-synthesis"
	} else if j.Source != "" {
		return empty, core.ErrRejected
	}
	r, e := w.c.Call(ctx, path, core.Object{"model": w.p.Upstream, "input": in, "parameters": params}, true)
	if e != nil {
		return empty, e
	}
	defer r.Close()
	var result response
	if core.Decode(r, 1<<20, &result) != nil {
		return empty, core.ErrUnknown
	}
	if result.Code != "" || result.Output.State == "FAILED" {
		return empty, core.ErrRejected
	}
	if !transport.ID(result.Output.ID) {
		return empty, core.ErrUnknown
	}
	return core.Result{Remote: result.Output.ID}, nil
}
func (w *Wan) Poll(ctx context.Context, id string) (core.Result, error) {
	var empty core.Result
	if !transport.ID(id) {
		return empty, core.ErrRejected
	}
	r, e := w.c.Call(ctx, "/api/v1/tasks/"+id, nil, false)
	if e != nil {
		return empty, e
	}
	defer r.Close()
	var result response
	if core.Decode(r, 1<<20, &result) != nil {
		return empty, core.ErrRetry
	}
	o := result.Output
	if result.Code != "" || o.ID != id {
		return empty, core.ErrRejected
	}
	switch o.State {
	case "PENDING", "RUNNING":
		return core.Result{Remote: id}, nil
	case "UNKNOWN":
		return empty, core.ErrRetry
	case "SUCCEEDED":
		link := o.Video
		if !w.p.FirstFrame {
			if len(o.Results) != 1 || o.Results[0].Code != "" {
				return empty, core.ErrOutput
			}
			link = o.Results[0].URL
		}
		if !strings.HasPrefix(link, "https://") || len(link) > 8192 {
			return empty, core.ErrOutput
		}
		return core.Result{Files: []core.Handle{{URL: link}}}, nil
	default:
		return empty, core.ErrRejected
	}
}
func (w *Wan) Fetch(ctx context.Context, h core.Handle) (io.ReadCloser, error) {
	return w.c.Download(ctx, h.URL)
}
