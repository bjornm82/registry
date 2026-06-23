package config

import (
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if len(cfg.Operators) != 2 {
		t.Fatalf("expected 2 operators, got %d", len(cfg.Operators))
	}

	source := cfg.Operators[0]
	if source.Kind != plugin.KindSource || source.Name != "s3" {
		t.Fatalf("expected s3 source, got %#v", source)
	}
	if source.Config["bucket"] != "example-bucket" {
		t.Fatalf("expected example bucket, got %#v", source.Config["bucket"])
	}

	format := cfg.Operators[1]
	if format.Kind != plugin.KindFormat || format.Name != "csv" {
		t.Fatalf("expected csv format, got %#v", format)
	}
	if format.Config["delimiter"] != "," {
		t.Fatalf("expected comma delimiter, got %#v", format.Config["delimiter"])
	}
}
