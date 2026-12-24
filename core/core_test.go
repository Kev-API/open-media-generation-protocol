package core

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestProfiles(t *testing.T) {
	for _, op := range []string{"image.generate", "video.generate", "image.edit", "video.edit", "speech.synthesize", "music.generate", "audio.generate"} {
		p := Profile{ID: "demo", Family: "test", Revision: "1", Upstream: "demo", Operation: op, MaxCount: 1, MIME: Kind(op) + "/demo"}
		r := Request{Model: "demo", Operation: op, Input: p.roles()}
		for i := range r.Input {
			if r.Input[i].Type == "text" {
				r.Input[i].Text = "ok"
			} else {
				r.Input[i].Asset = "asset_A"
			}
		}
		if _, path := p.Validate(r); path != "" {
			t.Fatal(op, path)
		}
		if _, err := json.Marshal(p.Capability()); err != nil {
			t.Fatal(err)
		}
		n := 0
		r.Parameters = &Params{Count: &n}
		if _, path := p.Validate(r); path != "/parameters/count" {
			t.Fatal(op, path)
		}
		r.Parameters = nil
		r.Input[0].Role = "wrong"
		if _, path := p.Validate(r); path != "/input" {
			t.Fatal(op, path)
		}
	}
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil || strings.Contains(string(out), "new-api") {
		t.Fatal("unexpected dependency", err)
	}
}
