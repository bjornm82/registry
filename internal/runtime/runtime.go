// Package runtime creates typed plugin operators from runtime configuration.
package runtime

import (
	"context"
	"fmt"

	"github.com/bjornm82/registry/internal/plugin"
	"github.com/bjornm82/registry/internal/registry"
)

// Pipeline defines an ordered set of operators used by a runtime workflow.
type Pipeline struct {
	Operators []OperatorConfig `json:"operators" jsonschema:"minItems=1" jsonschema_description:"Contains the source, format, sink, and other operators in the pipeline."`
}

// Config is the pipeline configuration consumed by the runtime.
type Config = Pipeline

// OperatorConfig selects a plugin and provides its configuration.
type OperatorConfig struct {
	Kind   plugin.Kind   `json:"kind" jsonschema:"enum=source,enum=sink,enum=format" jsonschema_description:"The role provided by the selected plugin."`
	Name   string        `json:"name" jsonschema_description:"The registered plugin name."`
	Config plugin.Config `json:"config" jsonschema_description:"Plugin-specific settings."`
}

// Runtime creates operators through a plugin registry.
type Runtime struct {
	registry *registry.Registry
}

// New creates a runtime backed by reg.
func New(reg *registry.Registry) *Runtime {
	return &Runtime{
		registry: reg,
	}
}

// NewOperator creates a plugin from cfg.
func (r *Runtime) NewOperator(ctx context.Context, cfg OperatorConfig) (plugin.Operator, error) {
	return r.registry.New(ctx, cfg.Kind, cfg.Name, cfg.Config)
}

// NewSource creates a source plugin from cfg.
func (r *Runtime) NewSource(ctx context.Context, cfg OperatorConfig) (plugin.Source, error) {
	op, err := r.registry.New(ctx, plugin.KindSource, cfg.Name, cfg.Config)
	if err != nil {
		return nil, err
	}

	source, ok := op.(plugin.Source)
	if !ok {
		return nil, fmt.Errorf("plugin is not a source: %s", cfg.Name)
	}

	return source, nil
}

// NewFormat creates a format plugin from cfg.
func (r *Runtime) NewFormat(ctx context.Context, cfg OperatorConfig) (plugin.Format, error) {
	op, err := r.registry.New(ctx, plugin.KindFormat, cfg.Name, cfg.Config)
	if err != nil {
		return nil, err
	}

	format, ok := op.(plugin.Format)
	if !ok {
		return nil, fmt.Errorf("plugin is not a format: %s", cfg.Name)
	}

	return format, nil
}

// NewSink creates a sink plugin from cfg.
func (r *Runtime) NewSink(ctx context.Context, cfg OperatorConfig) (plugin.Sink, error) {
	op, err := r.registry.New(ctx, plugin.KindSink, cfg.Name, cfg.Config)
	if err != nil {
		return nil, err
	}

	sink, ok := op.(plugin.Sink)
	if !ok {
		return nil, fmt.Errorf("plugin is not a sink: %s", cfg.Name)
	}

	return sink, nil
}
