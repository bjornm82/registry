// Package registry stores plugin descriptors and creates plugin instances.
package registry

import (
	"context"
	"fmt"

	"github.com/bjornm82/registry/internal/plugin"
)

// Registry stores plugin descriptors by kind and name.
type Registry struct {
	plugins map[plugin.Kind]map[string]plugin.Descriptor
}

// New creates an empty plugin registry.
func New() *Registry {
	return &Registry{
		plugins: make(map[plugin.Kind]map[string]plugin.Descriptor),
	}
}

// NewWithDescriptors creates a registry and registers descriptors.
func NewWithDescriptors(descriptors ...plugin.Descriptor) (*Registry, error) {
	reg := New()

	for _, descriptor := range descriptors {
		if err := reg.Register(descriptor); err != nil {
			return nil, err
		}
	}

	return reg, nil
}

// Register adds a plugin descriptor to the registry.
func (r *Registry) Register(d plugin.Descriptor) error {
	if err := d.Validate(); err != nil {
		return err
	}

	if r.plugins[d.Kind] == nil {
		r.plugins[d.Kind] = make(map[string]plugin.Descriptor)
	}

	if _, exists := r.plugins[d.Kind][d.Name]; exists {
		return fmt.Errorf("%w: %s/%s", plugin.ErrDuplicatePlugin, d.Kind, d.Name)
	}

	r.plugins[d.Kind][d.Name] = d
	return nil
}

// New creates a plugin operator by kind and name.
func (r *Registry) New(ctx context.Context, kind plugin.Kind, name string, cfg plugin.Config) (plugin.Operator, error) {
	byKind, ok := r.plugins[kind]
	if !ok {
		return nil, fmt.Errorf("%w: %s/%s", plugin.ErrUnknownPlugin, kind, name)
	}

	d, ok := byKind[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s/%s", plugin.ErrUnknownPlugin, kind, name)
	}

	return d.New(ctx, cfg)
}

// Names returns registered plugin names for kind.
func (r *Registry) Names(kind plugin.Kind) []string {
	byKind := r.plugins[kind]
	names := make([]string, 0, len(byKind))

	for name := range byKind {
		names = append(names, name)
	}

	return names
}
