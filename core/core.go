// Package core describes the portable media operations and adapter boundary.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const Version = "v0.1.0-draft"
const MaxFile = 100 << 20

var (
	ErrUnknown  = errors.New("provider acceptance unknown")
	ErrRejected = errors.New("provider rejected")
	ErrOutput   = errors.New("invalid output")
	ErrRetry    = errors.New("retry read")
)

type Object = map[string]any
type Input struct {
	Type  string `json:"type"`
	Role  string `json:"role"`
	Text  string `json:"text,omitempty"`
	Asset string `json:"asset_id,omitempty"`
}
type Params struct {
	Count   *int `json:"count,omitempty"`
	Seconds *int `json:"duration_seconds,omitempty"`
}
type Request struct {
	Model      string            `json:"model"`
	Operation  string            `json:"operation"`
	Input      []Input           `json:"input"`
	Parameters *Params           `json:"parameters,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Webhook    *struct {
		Destination string `json:"destination_id"`
	} `json:"webhook,omitempty"`
}
type Profile struct {
	ID, Family, Revision, Upstream, Operation, MIME string
	MaxCount                                        int
	Durations                                       []int
	FirstFrame, Cancel                              bool
}

func Kind(op string) string {
	switch op {
	case "image.generate", "image.edit":
		return "image"
	case "video.generate", "video.edit":
		return "video"
	case "audio.generate", "music.generate", "speech.synthesize":
		return "audio"
	}
	return ""
}
func (p Profile) Check() error {
	k := Kind(p.Operation)
	if k == "" || p.ID == "" || p.Family == "" || p.Revision == "" || p.Upstream == "" || !strings.HasPrefix(p.MIME, k+"/") || p.MaxCount < 1 || p.MaxCount > 16 || p.FirstFrame && p.Operation != "video.generate" || k == "image" && len(p.Durations) > 0 {
		return errors.New("invalid profile")
	}
	for _, n := range p.Durations {
		if n < 1 || n > 3600 {
			return errors.New("invalid duration")
		}
	}
	return nil
}
func (p Profile) roles() []Input {
	prompt := Input{Type: "text", Role: "prompt"}
	if p.Operation == "speech.synthesize" {
		prompt.Role = "script"
	}
	if strings.HasSuffix(p.Operation, ".edit") {
		k := Kind(p.Operation)
		return []Input{{Type: k, Role: "source_" + k}, prompt}
	}
	if p.FirstFrame {
		return []Input{{Type: "image", Role: "first_frame"}, prompt}
	}
	return []Input{prompt}
}

var id = regexp.MustCompile("^asset_[A-Za-z0-9._~-]+$")

type Job struct {
	Profile        Profile
	Prompt, Source string
	Count, Seconds int
	// Resolve authorizes the pinned input in the host, never in the adapter.
	Resolve func(context.Context, string) ([]byte, error) `json:"-"`
}

func (p Profile) Validate(r Request) (Job, string) {
	j := Job{Profile: p, Count: 1}
	if p.Check() != nil || r.Model != p.ID || r.Operation != p.Operation {
		return j, "/operation"
	}
	roles := p.roles()
	if len(roles) != len(r.Input) {
		return j, "/input"
	}
	for i, v := range r.Input {
		if v.Type != roles[i].Type || v.Role != roles[i].Role {
			return j, "/input"
		}
		if v.Type == "text" {
			if v.Asset != "" || strings.TrimSpace(v.Text) == "" || utf8.RuneCountInString(v.Text) > 4096 {
				return j, "/input"
			}
			j.Prompt = v.Text
		} else {
			if v.Text != "" || !id.MatchString(v.Asset) {
				return j, "/input"
			}
			j.Source = v.Asset
		}
	}
	if len(p.Durations) > 0 {
		j.Seconds = p.Durations[0]
	}
	if v := r.Parameters; v != nil {
		if v.Count != nil {
			j.Count = *v.Count
			if j.Count < 1 || j.Count > p.MaxCount {
				return j, "/parameters/count"
			}
		}
		if v.Seconds != nil {
			j.Seconds = *v.Seconds
			if !slices.Contains(p.Durations, j.Seconds) {
				return j, "/parameters/duration_seconds"
			}
		}
	}
	return j, ""
}
func (p Profile) Capability(features ...string) Object {
	roles := p.roles()
	items := []Object{}
	types := []string{}
	for _, r := range roles {
		props := Object{"type": Object{"const": r.Type}, "role": Object{"const": r.Role}}
		field := "asset_id"
		if r.Type == "text" {
			field = "text"
			props[field] = Object{"type": "string", "minLength": 1, "maxLength": 4096, "pattern": `\S`}
		} else {
			props[field] = Object{"type": "string", "pattern": id.String()}
		}
		items = append(items, Object{"type": "object", "properties": props, "required": []string{"type", "role", field}, "additionalProperties": false})
		types = append(types, r.Type)
	}
	params := Object{"count": Object{"type": "integer", "minimum": 1, "maximum": p.MaxCount, "default": 1}}
	if len(p.Durations) > 0 {
		params["duration_seconds"] = Object{"type": "integer", "enum": p.Durations, "default": p.Durations[0]}
	}
	input := Object{"type": "array", "prefixItems": items, "items": false, "minItems": len(roles), "maxItems": len(roles)}
	schema := Object{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "additionalProperties": false, "required": []string{"input"}, "properties": Object{"input": input, "parameters": Object{"type": "object", "additionalProperties": false, "properties": params}}}
	fs := append([]string{}, features...)
	if p.Cancel {
		fs = append(fs, "cancel")
	}
	return Object{"operation": p.Operation, "input_types": types, "features": fs, "request_schema": schema, "output_roles": []Object{{"role": "primary", "type": Kind(p.Operation), "min_per_item": 1, "max_per_item": 1}}, "output_mime_types": Object{"primary": []string{p.MIME}}}
}

// Handle never contains an access token. A short-lived URL stays in memory.
type Handle struct {
	Index   int
	Inline  []byte
	URL, ID string
}
type Result struct {
	Remote string
	Files  []Handle
	Failed map[int]string
}
type Provider interface {
	Describe() Profile
	Submit(context.Context, Job) (Result, error)
	Poll(context.Context, string) (Result, error)
	Fetch(context.Context, Handle) (io.ReadCloser, error)
}
type Reconciler interface {
	Reconcile(context.Context, string) (Result, error)
}
type Canceller interface {
	Cancel(context.Context, string) (confirmed bool, err error)
}
type Registry map[string]Provider

func (r Registry) Register(p Provider) error {
	s := p.Describe()
	_, cancel := p.(Canceller)
	if s.Check() != nil || r[s.ID] != nil || s.Cancel && !cancel {
		return errors.New("unusable provider profile")
	}
	r[s.ID] = p
	return nil
}

type HTTP interface {
	Do(*http.Request) (*http.Response, error)
}

// Decode one bounded JSON response. Never surface its body in errors.
func Decode(r io.Reader, limit int64, v any) error {
	data, e := io.ReadAll(io.LimitReader(r, limit+1))
	if e != nil || int64(len(data)) > limit || json.Unmarshal(data, v) != nil {
		return ErrOutput
	}
	return nil
}
