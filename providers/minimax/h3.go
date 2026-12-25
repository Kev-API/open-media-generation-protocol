// Package minimax implements the asynchronous H3 V2 text-to-video contract.
package minimax

import (
	"context"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
)

type H3 struct {
	profile core.Profile
	client  transport.Client
}

func New(p core.Profile, c transport.Client) (*H3, error) {
	if p.Check() != nil || p.Family != "minimax" || p.Revision != "1" || p.Operation != "video.generate" ||
		p.Upstream != "MiniMax-H3" || p.MIME != "video/mp4" || p.FirstFrame || p.Cancel ||
		p.MaxCount != 1 || len(p.Durations) == 0 || c.Check() != nil {
		return nil, core.ErrRejected
	}
	for i, n := range p.Durations {
		if n < 4 || n > 15 || slices.Contains(p.Durations[:i], n) {
			return nil, core.ErrRejected
		}
	}
	p.Durations = slices.Clone(p.Durations)
	c.FileHosts = slices.Clone(c.FileHosts)
	return &H3{profile: p, client: c}, nil
}

func (h *H3) Describe() core.Profile {
	p := h.profile
	p.Durations = slices.Clone(p.Durations)
	return p
}

func (h *H3) Submit(ctx context.Context, j core.Job) (core.Result, error) {
	var empty core.Result
	if j.Profile.ID != h.profile.ID || j.Count != 1 || j.Source != "" || strings.TrimSpace(j.Prompt) == "" ||
		utf8.RuneCountInString(j.Prompt) > 4096 || !slices.Contains(h.profile.Durations, j.Seconds) {
		return empty, core.ErrRejected
	}
	payload := core.Object{"model": h.profile.Upstream, "content": []core.Object{{"type": "text", "text": j.Prompt}},
		"resolution": "768P", "duration": j.Seconds, "ratio": "16:9", "generate_audio": false, "response_format": "task"}
	r, err := h.client.Call(ctx, "/v2/video_generation", payload, false)
	if err != nil {
		return empty, err
	}
	defer r.Close()
	var result struct {
		ID    string `json:"task_id"`
		Error any
		Base  *struct {
			Code int `json:"status_code"`
		} `json:"base_resp"`
	}
	if core.Decode(r, 1<<20, &result) != nil {
		return empty, core.ErrUnknown
	}
	if result.Error != nil || result.Base != nil && result.Base.Code != 0 {
		if result.ID != "" {
			return empty, core.ErrUnknown
		}
		return empty, core.ErrRejected
	}
	if !transport.ID(result.ID) {
		return empty, core.ErrUnknown
	}
	return core.Result{Remote: result.ID}, nil
}

func (h *H3) Poll(ctx context.Context, id string) (core.Result, error) {
	var empty core.Result
	if !transport.ID(id) {
		return empty, core.ErrRejected
	}
	r, err := h.client.Call(ctx, "/v2/query/video_generation/"+id, nil, false)
	if err != nil {
		return empty, err
	}
	defer r.Close()
	var response struct {
		Error any
		Task  struct {
			ID, Status, Model, Modality string
			TaskType                    string `json:"task_type"`
			Content                     struct{ URL string }
			Error                       any
		}
	}
	if core.Decode(r, 1<<20, &response) != nil {
		return empty, core.ErrRetry
	}
	t := response.Task
	if response.Error != nil || t.ID == "" {
		return empty, core.ErrRetry
	}
	if t.ID != id || t.Model != "" && t.Model != h.profile.Upstream || t.Modality != "" && t.Modality != "video" ||
		t.TaskType != "" && t.TaskType != "generation" {
		return empty, core.ErrOutput
	}
	switch t.Status {
	case "queued", "running":
		return core.Result{Remote: id}, nil
	case "failed", "cancelled":
		return empty, core.ErrRejected
	case "succeeded":
		link := t.Content.URL
		if t.Error != nil || len(link) > 8192 || !strings.HasPrefix(link, "https://") {
			return empty, core.ErrOutput
		}
		return core.Result{Files: []core.Handle{{URL: link}}}, nil
	default:
		return empty, core.ErrRetry
	}
}

func (h *H3) Fetch(ctx context.Context, file core.Handle) (io.ReadCloser, error) {
	return h.client.Download(ctx, file.URL)
}
