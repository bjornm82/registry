// Package s3 provides an S3 source plugin.
package s3

import (
	"context"
	"fmt"

	"github.com/bjornm82/registry/internal/plugin"
)

// Source reads data from S3.
type Source struct {
	bucket string
	prefix string
}

// Config configures the S3 source plugin.
type Config struct {
	Bucket string `json:"bucket" jsonschema:"minLength=1" jsonschema_description:"The S3 bucket to read from."`
	Prefix string `json:"prefix,omitempty" jsonschema_description:"Limits reads to keys under this prefix."`
}

// Descriptor returns the S3 source plugin descriptor.
func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Name:   "s3",
		Kind:   plugin.KindSource,
		Config: Config{},
		New:    New,
	}
}

// New creates an S3 source plugin.
func New(_ context.Context, cfg plugin.Config) (plugin.Operator, error) {
	bucket, err := stringValue(cfg, "bucket")
	if err != nil {
		return nil, err
	}

	prefix, _ := cfg["prefix"].(string)

	return &Source{
		bucket: bucket,
		prefix: prefix,
	}, nil
}

// Open prepares the S3 source for use.
func (s *Source) Open(_ context.Context) error {
	return nil
}

// Read reads data from the configured S3 location.
func (s *Source) Read(_ context.Context) ([]byte, error) {
	return []byte("example payload from s3"), nil
}

// Close releases resources held by the S3 source.
func (s *Source) Close() error {
	return nil
}

func stringValue(cfg plugin.Config, key string) (string, error) {
	value, ok := cfg[key]
	if !ok {
		return "", fmt.Errorf("missing config key: %s", key)
	}

	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("invalid config key %s: expected string", key)
	}

	if text == "" {
		return "", fmt.Errorf("invalid config key %s: empty string", key)
	}

	return text, nil
}
