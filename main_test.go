package main

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

func TestRunDefaultConfig(t *testing.T) {
	output := captureStdout(t, func() {
		if err := run(nil); err != nil {
			t.Fatalf("run default config: %v", err)
		}
	})

	if !strings.Contains(output, "example payload from s3") {
		t.Fatalf("expected s3 payload, got %q", output)
	}
}

func TestRunWithPipelineFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipeline.json")
	if err := os.WriteFile(path, []byte(`{
		"operators": [
			{
				"kind": "source",
				"name": "s3",
				"config": {
					"bucket": "example-bucket"
				}
			}
		]
	}`), 0o600); err != nil {
		t.Fatalf("write pipeline: %v", err)
	}

	output := captureStdout(t, func() {
		if err := run([]string{path}); err != nil {
			t.Fatalf("run pipeline: %v", err)
		}
	})

	if !strings.Contains(output, "example payload from s3") {
		t.Fatalf("expected s3 payload, got %q", output)
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipeline.json")
	if err := os.WriteFile(path, []byte(`{
		"operators": [
			{
				"kind": "source",
				"name": "local",
				"config": {
					"path": "input.txt"
				}
			}
		]
	}`), 0o600); err != nil {
		t.Fatalf("write pipeline: %v", err)
	}

	cfg, err := loadConfig([]string{path})
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	want := plugin.Config{"path": "input.txt"}
	got := cfg.Operators[0].Config
	if cfg.Operators[0].Kind != plugin.KindSource || cfg.Operators[0].Name != "local" {
		t.Fatalf("unexpected operator: %#v", cfg.Operators[0])
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected config %#v, got %#v", want, got)
	}
}

func TestLoadConfigRejectsBadArgs(t *testing.T) {
	if _, err := loadConfig([]string{"a.json", "b.json"}); err == nil {
		t.Fatalf("expected usage error")
	}
}

func TestLoadConfigRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipeline.json")
	if err := os.WriteFile(path, []byte(`{`), 0o600); err != nil {
		t.Fatalf("write pipeline: %v", err)
	}

	if _, err := loadConfig([]string{path}); err == nil {
		t.Fatalf("expected decode error")
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe stdout: %v", err)
	}

	os.Stdout = writer
	defer func() {
		os.Stdout = old
	}()

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}

	return string(data)
}
