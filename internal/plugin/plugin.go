// Package plugin defines shared plugin contracts and descriptors.
package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
)

var (
	// ErrUnknownPlugin is returned when a requested plugin is not registered.
	ErrUnknownPlugin = errors.New("unknown plugin")
	// ErrDuplicatePlugin is returned when a plugin name is registered twice for a kind.
	ErrDuplicatePlugin = errors.New("duplicate plugin")
	// ErrInvalidDescriptor is returned when a plugin descriptor is incomplete.
	ErrInvalidDescriptor = errors.New("invalid plugin descriptor")
)

// Kind identifies the role a plugin provides.
type Kind string

const (
	// KindSource identifies plugins that read raw input data.
	KindSource Kind = "source"
	// KindSink identifies plugins that write output data.
	KindSink Kind = "sink"
	// KindFormat identifies plugins that encode and decode records.
	KindFormat Kind = "format"
)

// Config contains plugin-specific configuration values.
type Config map[string]any

// Operator is the base lifecycle implemented by every plugin.
type Operator interface {
	Open(ctx context.Context) error
	Close() error
}

// Source reads raw input bytes.
type Source interface {
	Operator
	Read(ctx context.Context) ([]byte, error)
}

// Sink writes raw output bytes.
type Sink interface {
	Operator
	Write(ctx context.Context, data []byte) error
}

// Format converts between streams and structured records.
type Format interface {
	Decode(ctx context.Context, r io.Reader) (RecordReader, error)
	Encode(ctx context.Context, w io.Writer) (RecordWriter, error)
}

// RecordReader reads structured records from a format decoder.
type RecordReader interface {
	Next(ctx context.Context) (Record, error)
	Close() error
}

// RecordWriter writes structured records through a format encoder.
type RecordWriter interface {
	Write(ctx context.Context, record Record) error
	Close() error
}

// Record is a single structured data item.
type Record map[string]any

// Factory constructs a plugin operator from configuration.
type Factory func(ctx context.Context, cfg Config) (Operator, error)

// Descriptor describes a plugin that can be registered.
type Descriptor struct {
	Name   string  `json:"name" jsonschema_description:"The unique plugin name within its kind."`
	Kind   Kind    `json:"kind" jsonschema:"enum=source,enum=sink,enum=format" jsonschema_description:"The role provided by the plugin."`
	Config any     `json:"-"`
	New    Factory `json:"-"`
}

// Validate checks that the descriptor has all required fields.
func (d Descriptor) Validate() error {
	if d.Name == "" {
		return fmt.Errorf("%w: missing name", ErrInvalidDescriptor)
	}

	if d.Kind == "" {
		return fmt.Errorf("%w: missing kind", ErrInvalidDescriptor)
	}

	if d.New == nil {
		return fmt.Errorf("%w: missing factory", ErrInvalidDescriptor)
	}

	return nil
}
