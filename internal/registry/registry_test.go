package registry

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

type testOperator struct {
	cfg plugin.Config
}

func (testOperator) Open(context.Context) error { return nil }
func (testOperator) Close() error               { return nil }

func testDescriptor(name string, kind plugin.Kind) plugin.Descriptor {
	return plugin.Descriptor{
		Name: name,
		Kind: kind,
		New: func(_ context.Context, cfg plugin.Config) (plugin.Operator, error) {
			return testOperator{cfg: cfg}, nil
		},
	}
}

func TestRegisterAndNew(t *testing.T) {
	reg := New()
	descriptor := testDescriptor("memory", plugin.KindSource)

	if err := reg.Register(descriptor); err != nil {
		t.Fatalf("register descriptor: %v", err)
	}

	op, err := reg.New(context.Background(), plugin.KindSource, "memory", plugin.Config{"path": "input"})
	if err != nil {
		t.Fatalf("new operator: %v", err)
	}

	got, ok := op.(testOperator)
	if !ok {
		t.Fatalf("expected testOperator, got %T", op)
	}
	if got.cfg["path"] != "input" {
		t.Fatalf("expected config to be passed through, got %#v", got.cfg)
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	reg := New()
	descriptor := testDescriptor("memory", plugin.KindSource)

	if err := reg.Register(descriptor); err != nil {
		t.Fatalf("register descriptor: %v", err)
	}
	if err := reg.Register(descriptor); !errors.Is(err, plugin.ErrDuplicatePlugin) {
		t.Fatalf("expected ErrDuplicatePlugin, got %v", err)
	}
}

func TestNewUnknownPlugin(t *testing.T) {
	reg := New()

	_, err := reg.New(context.Background(), plugin.KindSource, "missing", nil)
	if !errors.Is(err, plugin.ErrUnknownPlugin) {
		t.Fatalf("expected ErrUnknownPlugin, got %v", err)
	}
}

func TestNewWithDescriptors(t *testing.T) {
	reg, err := NewWithDescriptors(testDescriptor("source", plugin.KindSource))
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}

	names := reg.Names(plugin.KindSource)
	if !reflect.DeepEqual(names, []string{"source"}) {
		t.Fatalf("expected source name, got %#v", names)
	}
}

func TestNewWithDescriptorsReturnsRegisterError(t *testing.T) {
	_, err := NewWithDescriptors(plugin.Descriptor{})
	if !errors.Is(err, plugin.ErrInvalidDescriptor) {
		t.Fatalf("expected ErrInvalidDescriptor, got %v", err)
	}
}
