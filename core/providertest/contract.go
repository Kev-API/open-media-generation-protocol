// Package providertest runs offline contract checks against a configured adapter.
package providertest

import (
	"github.com/Kev-API/open-media-generation-protocol/core"
	"reflect"
	"testing"
)

func Check(t testing.TB, p core.Provider, valid core.Request) {
	t.Helper()
	registry := core.Registry{}
	if registry.Register(p) != nil || registry.Register(p) == nil {
		t.Fatal("registry contract")
	}
	spec := p.Describe()
	if !reflect.DeepEqual(spec, p.Describe()) {
		t.Fatal("unstable profile")
	}
	if _, path := spec.Validate(valid); path != "" {
		t.Fatal(path)
	}
	valid.Input = nil
	if _, path := spec.Validate(valid); path == "" {
		t.Fatal("accepted missing input")
	}
}
