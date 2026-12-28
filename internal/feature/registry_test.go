package feature_test

import (
	"context"
	"errors"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/jo-hoe/todomanager/internal/feature"
)

type stubFeature struct{ name string }

func (s *stubFeature) Name() string                { return s.name }
func (s *stubFeature) Run(_ context.Context) error { return nil }

func TestRegistry_Build_UnknownType(t *testing.T) {
	reg := feature.Registry{}
	_, err := reg.Build(feature.FeatureConfig{Name: "x", Type: "unknown"}, feature.Deps{})
	if err == nil {
		t.Error("expected error for unknown feature type")
	}
}

func TestRegistry_Build_DispatchesToFactory(t *testing.T) {
	called := false
	reg := feature.Registry{
		"stub": func(deps feature.Deps, raw yaml.Node) (feature.Feature, error) {
			called = true
			if deps.InstanceName != "my-instance" {
				return nil, errors.New("InstanceName not set")
			}
			return &stubFeature{name: deps.InstanceName}, nil
		},
	}
	f, err := reg.Build(feature.FeatureConfig{Name: "my-instance", Type: "stub"}, feature.Deps{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !called {
		t.Error("factory was not called")
	}
	if f.Name() != "my-instance" {
		t.Errorf("want Name=my-instance, got %s", f.Name())
	}
}
