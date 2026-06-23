package local

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

func TestDescriptor(t *testing.T) {
	descriptor := Descriptor()

	if descriptor.Name != "local" {
		t.Fatalf("expected name local, got %s", descriptor.Name)
	}
	if descriptor.Kind != plugin.KindSource {
		t.Fatalf("expected source kind, got %s", descriptor.Kind)
	}
	if _, ok := descriptor.Config.(Config); !ok {
		t.Fatalf("expected Config, got %T", descriptor.Config)
	}
}

func TestNewAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("file data"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	op, err := New(context.Background(), plugin.Config{"path": path})
	if err != nil {
		t.Fatalf("new source: %v", err)
	}

	source, ok := op.(*Source)
	if !ok {
		t.Fatalf("expected *Source, got %T", op)
	}

	data, err := source.Read(context.Background())
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	if string(data) != "file data" {
		t.Fatalf("unexpected data: %q", data)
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
		{name: "missing path", cfg: plugin.Config{}},
		{name: "non string path", cfg: plugin.Config{"path": 1}},
		{name: "empty path", cfg: plugin.Config{"path": ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(context.Background(), tt.cfg); err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}

func TestReadMissingFile(t *testing.T) {
	source := &Source{path: filepath.Join(t.TempDir(), "missing.txt")}

	if _, err := source.Read(context.Background()); err == nil {
		t.Fatalf("expected read error")
	}
}
