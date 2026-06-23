// Package app wires runtime configuration into an executable workflow.
package app

import (
	"context"
	"fmt"

	"github.com/bjornm82/registry/internal/runtime"
)

// App runs the registry workflow.
type App struct {
	rt *runtime.Runtime
}

// New creates an app backed by rt.
func New(rt *runtime.Runtime) *App {
	return &App{rt: rt}
}

// Run executes the configured registry workflow.
func (a *App) Run(ctx context.Context, cfg runtime.Config) error {
	for _, operator := range cfg.Operators {
		if operator.Kind != "source" {
			continue
		}

		source, err := a.rt.NewSource(ctx, operator)
		if err != nil {
			return err
		}

		if err := source.Open(ctx); err != nil {
			return err
		}
		defer source.Close()

		data, err := source.Read(ctx)
		if err != nil {
			return err
		}

		fmt.Println(string(data))
		return nil
	}

	return fmt.Errorf("pipeline has no source operator")
}
