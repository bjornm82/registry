// Package local provides a local file source plugin.
package local

import (
	"context"
	"fmt"
	"os"

	"github.com/bjornm82/registry/internal/plugin"
)

// Source reads data from a local file.
type Source struct {
	path string
}

// Config configures the local source plugin.
type Config struct {
	Path string `json:"path" jsonschema:"minLength=1" jsonschema_description:"The file path to read."`
}

// Descriptor returns the local source plugin descriptor.
func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Name:   "local",
		Kind:   plugin.KindSource,
		Config: Config{},
		New:    New,
	}
}

// New creates a local file source plugin.
func New(_ context.Context, cfg plugin.Config) (plugin.Operator, error) {
	path, err := stringValue(cfg, "path")
	if err != nil {
		return nil, err
	}

	return &Source{path: path}, nil
}

// Open prepares the local source for use.
func (s *Source) Open(_ context.Context) error {
	return nil
}

// Read reads all data from the configured local file.
func (s *Source) Read(_ context.Context) ([]byte, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read local source: %w", err)
	}

	return data, nil
}

// Close releases resources held by the local source.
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
