// Package openai implements single-result Images and asynchronous Videos.
package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"io"
	"slices"
	"strings"
)

type Adapter struct {
	profile core.Profile
	http    transport.Client
}

func New(p core.Profile, c transport.Client) (*Adapter, error) {
	if p.Check() != nil || p.Family != "openai" || p.Revision != "1" || p.MaxCount != 1 || p.Cancel || p.FirstFrame || c.Check() != nil {
		return nil, core.ErrRejected
	}
	switch p.Operation {
	case "image.generate":
		if p.MIME != "image/png" {
			return nil, core.ErrRejected
		}
	case "video.generate":
		if p.MIME != "video/mp4" || len(p.Durations) == 0 {
			return nil, core.ErrRejected
		}
	default:
		return nil, core.ErrRejected
	}
	c.Base = strings.TrimRight(c.Base, "/")
	if !strings.HasSuffix(c.Base, "/v1") {
		c.Base += "/v1"
	}
	p.Durations = slices.Clone(p.Durations)
	return &Adapter{p, c}, nil
}
func (a *Adapter) Describe() core.Profile {
	p := a.profile
	p.Durations = slices.Clone(p.Durations)
	return p
}
func (a *Adapter) Submit(ctx context.Context, j core.Job) (core.Result, error) {
	p := a.profile
	if j.Profile.ID != p.ID || j.Count != 1 || j.Prompt == "" || j.Source != "" {
		return core.Result{}, core.ErrRejected
	}
	body := core.Object{"model": p.Upstream, "prompt": j.Prompt}
	if p.Operation == "video.generate" {
		if !slices.Contains(p.Durations, j.Seconds) {
			return core.Result{}, core.ErrRejected
		}
		body["seconds"] = j.Seconds
		body["size"] = "1280x720"
		return a.video(ctx, "", body)
	}
	body["n"] = 1
	body["size"] = "1024x1024"
	body["output_format"] = "png"
	r, err := a.http.Call(ctx, "/images/generations", body, false)
	if err != nil {
		return core.Result{}, err
	}
	defer r.Close()
	return Image(r)
}

type imagePart struct {
	B64 string `json:"b64_json"`
	URL string `json:"url"`
}
type parts []imagePart

func (p *parts) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '{' {
		var v imagePart
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*p = parts{v}
		return nil
	}
	return json.Unmarshal(b, (*[]imagePart)(p))
}
func Image(r io.Reader) (core.Result, error) {
	var v struct {
		Data    parts
		Error   any
		Success *bool
	}
	var empty core.Result
	if core.Decode(r, core.MaxFile*4/3+1<<20, &v) != nil {
		return empty, core.ErrOutput
	}
	if v.Error != nil || v.Success != nil && !*v.Success {
		return empty, core.ErrRejected
	}
	var link, encoded string
	for _, item := range v.Data {
		if item.URL != "" {
			if link != "" {
				return empty, core.ErrOutput
			}
			link = item.URL
		}
		if item.B64 != "" {
			if encoded != "" {
				return empty, core.ErrOutput
			}
			encoded = item.B64
		}
	}
	h := core.Handle{}
	if strings.HasPrefix(link, "data:image/png;base64,") && encoded == "" {
		encoded = link
	}
	if encoded != "" {
		b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, "data:image/png;base64,"))
		if e != nil || len(b) == 0 || len(b) > core.MaxFile {
			return empty, core.ErrOutput
		}
		h.Inline = b
	} else if strings.HasPrefix(link, "https://") && len(link) <= 8192 {
		h.URL = link
	} else {
		return empty, core.ErrOutput
	}
	return core.Result{Files: []core.Handle{h}}, nil
}
func (a *Adapter) video(ctx context.Context, id string, body any) (core.Result, error) {
	path := "/videos"
	if id != "" {
		path += "/" + id
	}
	r, e := a.http.Call(ctx, path, body, false)
	if e != nil {
		return core.Result{}, e
	}
	defer r.Close()
	var v struct {
		ID, Status string
		Task       string `json:"task_id"`
		Error      any
	}
	if core.Decode(r, 1<<20, &v) != nil {
		if id == "" {
			return core.Result{}, core.ErrUnknown
		}
		return core.Result{}, core.ErrRetry
	}
	if v.Error != nil {
		return core.Result{}, core.ErrRejected
	}
	if v.ID == "" {
		v.ID = v.Task
	}
	if id == "" {
		if !transport.ID(v.ID) {
			return core.Result{}, core.ErrUnknown
		}
		id = v.ID
	} else if v.ID != "" && v.ID != id {
		return core.Result{}, core.ErrOutput
	}
	switch strings.ToLower(v.Status) {
	case "completed", "success", "succeeded":
		if body == nil {
			return core.Result{Files: []core.Handle{{ID: id}}}, nil
		}
	case "failed", "cancelled", "canceled":
		return core.Result{}, core.ErrRejected
	}
	return core.Result{Remote: id}, nil
}
func (a *Adapter) Poll(ctx context.Context, id string) (core.Result, error) {
	if a.profile.Operation != "video.generate" || !transport.ID(id) {
		return core.Result{}, core.ErrRejected
	}
	return a.video(ctx, id, nil)
}
func (a *Adapter) Fetch(ctx context.Context, h core.Handle) (io.ReadCloser, error) {
	if a.profile.Operation == "image.generate" {
		if len(h.Inline) > 0 {
			return io.NopCloser(bytes.NewReader(h.Inline)), nil
		}
		return a.http.Download(ctx, h.URL)
	}
	if !transport.ID(h.ID) {
		return nil, core.ErrOutput
	}
	return a.http.Call(ctx, "/videos/"+h.ID+"/content", nil, false)
}
