// Package main starts the registry example application.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/bjornm82/registry/internal/app"
	"github.com/bjornm82/registry/internal/config"
	"github.com/bjornm82/registry/internal/plugins"
	"github.com/bjornm82/registry/internal/registry"
	"github.com/bjornm82/registry/internal/runtime"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	ctx := context.Background()

	reg, err := registry.NewWithDescriptors(plugins.Descriptors()...)
	if err != nil {
		return err
	}

	rt := runtime.New(reg)
	a := app.New(rt)

	cfg, err := loadConfig(args)
	if err != nil {
		return err
	}

	return a.Run(ctx, cfg)
}

func loadConfig(args []string) (runtime.Config, error) {
	if len(args) == 0 {
		return config.DefaultConfig(), nil
	}
	if len(args) != 1 {
		return runtime.Config{}, fmt.Errorf("usage: registry [pipeline.json]")
	}

	data, err := os.ReadFile(args[0])
	if err != nil {
		return runtime.Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg runtime.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return runtime.Config{}, fmt.Errorf("decode config: %w", err)
	}

	return cfg, nil
}
