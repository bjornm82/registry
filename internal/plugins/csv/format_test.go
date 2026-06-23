package csv

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/bjornm82/registry/internal/plugin"
)

func TestDescriptor(t *testing.T) {
	descriptor := Descriptor()

	if descriptor.Name != "csv" {
		t.Fatalf("expected name csv, got %s", descriptor.Name)
	}
	if descriptor.Kind != plugin.KindFormat {
		t.Fatalf("expected format kind, got %s", descriptor.Kind)
	}
	if _, ok := descriptor.Config.(Config); !ok {
		t.Fatalf("expected Config, got %T", descriptor.Config)
	}
}

func TestNew(t *testing.T) {
	op, err := New(context.Background(), plugin.Config{"delimiter": ";"})
	if err != nil {
		t.Fatalf("new format: %v", err)
	}

	format, ok := op.(*Format)
	if !ok {
		t.Fatalf("expected *Format, got %T", op)
	}
	if format.delimiter != ';' {
		t.Fatalf("expected semicolon delimiter, got %q", format.delimiter)
	}
}

func TestOpenClose(t *testing.T) {
	format := &Format{}

	if err := format.Open(context.Background()); err != nil {
		t.Fatalf("open format: %v", err)
	}
	if err := format.Close(); err != nil {
		t.Fatalf("close format: %v", err)
	}
}

func TestNewRejectsInvalidDelimiter(t *testing.T) {
	tests := []struct {
		name string
		cfg  plugin.Config
	}{
		{name: "non string", cfg: plugin.Config{"delimiter": 1}},
		{name: "empty", cfg: plugin.Config{"delimiter": ""}},
		{name: "too long", cfg: plugin.Config{"delimiter": "::"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(context.Background(), tt.cfg); err == nil {
				t.Fatalf("expected error")
			}
		})
	}
}

func TestDecode(t *testing.T) {
	op, err := New(context.Background(), plugin.Config{"delimiter": ";"})
	if err != nil {
		t.Fatalf("new format: %v", err)
	}

	reader, err := op.(*Format).Decode(context.Background(), bytes.NewBufferString("name;age\nBjorn;42\n"))
	if err != nil {
		t.Fatalf("decode csv: %v", err)
	}
	defer reader.Close()

	record, err := reader.Next(context.Background())
	if err != nil {
		t.Fatalf("read record: %v", err)
	}

	if record["name"] != "Bjorn" || record["age"] != "42" {
		t.Fatalf("unexpected record: %#v", record)
	}

	_, err = reader.Next(context.Background())
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestEncode(t *testing.T) {
	var buf bytes.Buffer

	op, err := New(context.Background(), nil)
	if err != nil {
		t.Fatalf("new format: %v", err)
	}

	writer, err := op.(*Format).Encode(context.Background(), &buf)
	if err != nil {
		t.Fatalf("encode csv: %v", err)
	}

	if err := writer.Write(context.Background(), plugin.Record{"name": "Bjorn"}); err != nil {
		t.Fatalf("write record: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	if got := buf.String(); got != "Bjorn\n" {
		t.Fatalf("unexpected csv: %q", got)
	}
}

func TestReaderClose(t *testing.T) {
	if err := (&Reader{}).Close(); err != nil {
		t.Fatalf("close reader: %v", err)
	}
}

func TestDecodeRequiresHeader(t *testing.T) {
	op, err := New(context.Background(), nil)
	if err != nil {
		t.Fatalf("new format: %v", err)
	}

	if _, err := op.(*Format).Decode(context.Background(), bytes.NewBuffer(nil)); err == nil {
		t.Fatalf("expected header error")
	}
}
