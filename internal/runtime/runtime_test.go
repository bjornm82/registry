package runtime

import (
	"context"
	"io"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
	"github.com/bjornm82/registry/internal/registry"
)

type sourceOperator struct{}

func (sourceOperator) Open(context.Context) error           { return nil }
func (sourceOperator) Close() error                         { return nil }
func (sourceOperator) Read(context.Context) ([]byte, error) { return []byte("data"), nil }

type formatOperator struct{}

func (formatOperator) Open(context.Context) error { return nil }
func (formatOperator) Close() error               { return nil }
func (formatOperator) Decode(context.Context, io.Reader) (plugin.RecordReader, error) {
	return nil, nil
}
func (formatOperator) Encode(context.Context, io.Writer) (plugin.RecordWriter, error) {
	return nil, nil
}

type sinkOperator struct{}

func (sinkOperator) Open(context.Context) error          { return nil }
func (sinkOperator) Close() error                        { return nil }
func (sinkOperator) Write(context.Context, []byte) error { return nil }

type plainOperator struct{}

func (plainOperator) Open(context.Context) error { return nil }
func (plainOperator) Close() error               { return nil }

func TestNewOperator(t *testing.T) {
	rt := New(testRegistry(t, plugin.Descriptor{
		Name: "source",
		Kind: plugin.KindSource,
		New: func(context.Context, plugin.Config) (plugin.Operator, error) {
			return sourceOperator{}, nil
		},
	}))

	op, err := rt.NewOperator(context.Background(), OperatorConfig{
		Kind: plugin.KindSource,
		Name: "source",
	})
	if err != nil {
		t.Fatalf("new operator: %v", err)
	}
	if _, ok := op.(sourceOperator); !ok {
		t.Fatalf("expected sourceOperator, got %T", op)
	}
}

func TestTypedOperators(t *testing.T) {
	rt := New(testRegistry(t,
		plugin.Descriptor{
			Name: "source",
			Kind: plugin.KindSource,
			New: func(context.Context, plugin.Config) (plugin.Operator, error) {
				return sourceOperator{}, nil
			},
		},
		plugin.Descriptor{
			Name: "format",
			Kind: plugin.KindFormat,
			New: func(context.Context, plugin.Config) (plugin.Operator, error) {
				return formatOperator{}, nil
			},
		},
		plugin.Descriptor{
			Name: "sink",
			Kind: plugin.KindSink,
			New: func(context.Context, plugin.Config) (plugin.Operator, error) {
				return sinkOperator{}, nil
			},
		},
	))

	if _, err := rt.NewSource(context.Background(), OperatorConfig{Name: "source"}); err != nil {
		t.Fatalf("new source: %v", err)
	}
	if _, err := rt.NewFormat(context.Background(), OperatorConfig{Name: "format"}); err != nil {
		t.Fatalf("new format: %v", err)
	}
	if _, err := rt.NewSink(context.Background(), OperatorConfig{Name: "sink"}); err != nil {
		t.Fatalf("new sink: %v", err)
	}
}

func TestTypedOperatorRejectsWrongType(t *testing.T) {
	rt := New(testRegistry(t, plugin.Descriptor{
		Name: "plain",
		Kind: plugin.KindSource,
		New: func(context.Context, plugin.Config) (plugin.Operator, error) {
			return plainOperator{}, nil
		},
	}))

	if _, err := rt.NewSource(context.Background(), OperatorConfig{Name: "plain"}); err == nil {
		t.Fatalf("expected type error")
	}
}

func TestTypedOperatorsReturnRegistryError(t *testing.T) {
	rt := New(registry.New())

	if _, err := rt.NewSource(context.Background(), OperatorConfig{Name: "missing"}); err == nil {
		t.Fatalf("expected source error")
	}
	if _, err := rt.NewFormat(context.Background(), OperatorConfig{Name: "missing"}); err == nil {
		t.Fatalf("expected format error")
	}
	if _, err := rt.NewSink(context.Background(), OperatorConfig{Name: "missing"}); err == nil {
		t.Fatalf("expected sink error")
	}
}

func testRegistry(t *testing.T, descriptors ...plugin.Descriptor) *registry.Registry {
	t.Helper()

	reg, err := registry.NewWithDescriptors(descriptors...)
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}

	return reg
}
