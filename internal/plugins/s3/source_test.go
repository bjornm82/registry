package s3

import (
	"context"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

func TestDescriptor(t *testing.T) {
	descriptor := Descriptor()

	if descriptor.Name != "s3" {
		t.Fatalf("expected name s3, got %s", descriptor.Name)
	}
	if descriptor.Kind != plugin.KindSource {
		t.Fatalf("expected source kind, got %s", descriptor.Kind)
	}
	if _, ok := descriptor.Config.(Config); !ok {
		t.Fatalf("expected Config, got %T", descriptor.Config)
	}
}

func TestNew(t *testing.T) {
	op, err := New(context.Background(), plugin.Config{
		"bucket": "bucket",
		"prefix": "prefix/",
	})
	if err != nil {
		t.Fatalf("new source: %v", err)
	}

	source, ok := op.(*Source)
	if !ok {
		t.Fatalf("expected *Source, got %T", op)
	}
	if source.bucket != "bucket" || source.prefix != "prefix/" {
		t.Fatalf("unexpected source config: %#v", source)
	}
}

func TestOpenClose(t *testing.T) {
	source := &Source{}

	if err := source.Open(context.Background()); err != nil {
		t.Fatalf("open source: %v", err)
	}
	if err := source.Close(); err != nil {
		t.Fatalf("close source: %v", err)
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  plugin.Config
	}{
		{name: "missing bucket", cfg: plugin.Config{}},
		{name: "non string bucket", cfg: plugin.Config{"bucket": 1}},
		{name: "empty bucket", cfg: plugin.Config{"bucket": ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(context.Background(), tt.cfg); err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}

func TestRead(t *testing.T) {
	data, err := (&Source{}).Read(context.Background())
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	if string(data) != "example payload from s3" {
		t.Fatalf("unexpected data: %q", data)
	}
}
