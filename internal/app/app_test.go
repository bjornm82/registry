package app

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
	"github.com/bjornm82/registry/internal/registry"
	"github.com/bjornm82/registry/internal/runtime"
)

type testSource struct {
	data []byte
}

func (s testSource) Open(context.Context) error {
	return nil
}

func (s testSource) Close() error {
	return nil
}

func (s testSource) Read(context.Context) ([]byte, error) {
	return s.data, nil
}

func TestRunPrintsFirstSource(t *testing.T) {
	reg, err := registry.NewWithDescriptors(plugin.Descriptor{
		Name: "memory",
		Kind: plugin.KindSource,
		New: func(context.Context, plugin.Config) (plugin.Operator, error) {
			return testSource{data: []byte("hello")}, nil
		},
	})
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}

	output := captureStdout(t, func() {
		err = New(runtime.New(reg)).Run(context.Background(), runtime.Config{
			Operators: []runtime.OperatorConfig{
				{Kind: plugin.KindFormat, Name: "ignored"},
				{Kind: plugin.KindSource, Name: "memory"},
			},
		})
	})
	if err != nil {
		t.Fatalf("run app: %v", err)
	}
	if strings.TrimSpace(output) != "hello" {
		t.Fatalf("expected output hello, got %q", output)
	}
}

func TestRunRequiresSource(t *testing.T) {
	reg := registry.New()

	err := New(runtime.New(reg)).Run(context.Background(), runtime.Config{})
	if err == nil || !strings.Contains(err.Error(), "no source") {
		t.Fatalf("expected no source error, got %v", err)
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
	if err != nil && !errors.Is(err, os.ErrClosed) {
		t.Fatalf("read stdout: %v", err)
	}

	return string(data)
}
