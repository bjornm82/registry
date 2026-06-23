// Package config provides application configuration defaults as example.
package config

import (
	"github.com/bjornm82/registry/internal/runtime"
)

// DefaultConfig returns the default runtime configuration.
func DefaultConfig() runtime.Config {
	return runtime.Config{
		Operators: []runtime.OperatorConfig{
			{
				Kind: "source",
				Name: "s3",
				Config: map[string]any{
					"bucket": "example-bucket",
					"prefix": "input/",
				},
			},
			{
				Kind: "format",
				Name: "csv",
				Config: map[string]any{
					"delimiter": ",",
				},
			},
		},
	}
}
