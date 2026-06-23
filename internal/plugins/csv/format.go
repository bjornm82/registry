// Package csv provides a CSV format plugin.
package csv

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"

	"github.com/bjornm82/registry/internal/plugin"
)

// Format encodes and decodes CSV records.
type Format struct {
	delimiter rune
}

// Config configures the CSV format plugin.
type Config struct {
	Delimiter string `json:"delimiter,omitempty" jsonschema:"minLength=1,maxLength=1" jsonschema_description:"Separates fields in the CSV stream."`
}

// Reader reads CSV rows as records.
type Reader struct {
	reader *csv.Reader
	header []string
}

// Writer writes records as CSV rows.
type Writer struct {
	writer *csv.Writer
}

// Descriptor returns the CSV format plugin descriptor.
func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Name:   "csv",
		Kind:   plugin.KindFormat,
		Config: Config{},
		New:    New,
	}
}

// New creates a CSV format plugin.
func New(_ context.Context, cfg plugin.Config) (plugin.Operator, error) {
	config := Config{
		Delimiter: ",",
	}

	if value, ok := cfg["delimiter"]; ok {
		text, ok := value.(string)
		if !ok || len(text) != 1 {
			return nil, fmt.Errorf("invalid delimiter: expected one character string")
		}

		config.Delimiter = text
	}

	return &Format{delimiter: rune(config.Delimiter[0])}, nil
}

// Open prepares the CSV format plugin for use.
func (f *Format) Open(_ context.Context) error {
	return nil
}

// Close releases resources held by the CSV format plugin.
func (f *Format) Close() error {
	return nil
}

// Decode creates a record reader from a CSV stream.
func (f *Format) Decode(_ context.Context, r io.Reader) (plugin.RecordReader, error) {
	reader := csv.NewReader(r)
	reader.Comma = f.delimiter

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}

	return &Reader{
		reader: reader,
		header: header,
	}, nil
}

// Encode creates a record writer for a CSV stream.
func (f *Format) Encode(_ context.Context, w io.Writer) (plugin.RecordWriter, error) {
	writer := csv.NewWriter(w)

	return &Writer{
		writer: writer,
	}, nil
}

// Next reads the next CSV row as a record.
func (r *Reader) Next(_ context.Context) (plugin.Record, error) {
	values, err := r.reader.Read()
	if err != nil {
		return nil, err
	}

	record := make(plugin.Record, len(r.header))

	for i, name := range r.header {
		if i < len(values) {
			record[name] = values[i]
		}
	}

	return record, nil
}

// Close releases resources held by the CSV reader.
func (r *Reader) Close() error {
	return nil
}

// Write writes record values as a CSV row.
func (w *Writer) Write(_ context.Context, record plugin.Record) error {
	values := make([]string, 0, len(record))

	for _, value := range record {
		values = append(values, fmt.Sprint(value))
	}

	if err := w.writer.Write(values); err != nil {
		return fmt.Errorf("write csv record: %w", err)
	}

	return nil
}

// Close flushes the CSV writer.
func (w *Writer) Close() error {
	w.writer.Flush()

	if err := w.writer.Error(); err != nil {
		return fmt.Errorf("flush csv writer: %w", err)
	}

	return nil
}
