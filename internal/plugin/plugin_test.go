package plugin

import (
	"context"
	"errors"
	"testing"
)

type testOperator struct{}

func (testOperator) Open(context.Context) error {
	return nil
}

func (testOperator) Close() error {
	return nil
}

func TestDescriptorValidate(t *testing.T) {
	factory := func(context.Context, Config) (Operator, error) {
		return testOperator{}, nil
	}

	tests := []struct {
		name       string
		descriptor Descriptor
		wantErr    bool
	}{
		{
			name: "valid",
			descriptor: Descriptor{
				Name: "test",
				Kind: KindSource,
				New:  factory,
			},
		},
		{
			name: "missing name",
			descriptor: Descriptor{
				Kind: KindSource,
				New:  factory,
			},
			wantErr: true,
		},
		{
			name: "missing kind",
			descriptor: Descriptor{
				Name: "test",
				New:  factory,
			},
			wantErr: true,
		},
		{
			name: "missing factory",
			descriptor: Descriptor{
				Name: "test",
				Kind: KindSource,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.descriptor.Validate()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidDescriptor) {
					t.Fatalf("expected ErrInvalidDescriptor, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
