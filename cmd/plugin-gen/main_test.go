package main

import (
	"go/ast"
	"go/parser"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePluginPackage(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "source.go", `package sample

import "github.com/bjornm82/registry/internal/plugin"

func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Name: "sample",
		Kind: plugin.KindSource,
		New: New,
	}
}
`)

	plugin, ok, err := parsePluginPackage(dir)
	if err != nil {
		t.Fatalf("parse plugin package: %v", err)
	}
	if !ok {
		t.Fatalf("expected plugin")
	}
	if plugin.Name != "sample" || plugin.Kind != "source" {
		t.Fatalf("unexpected plugin: %#v", plugin)
	}
	if !strings.HasSuffix(plugin.ImportPath, filepath.ToSlash(dir)) {
		t.Fatalf("unexpected import path: %s", plugin.ImportPath)
	}
}

func TestParsePluginPackageWithoutDescriptor(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "source.go", `package sample
type Config struct{}
`)

	_, ok, err := parsePluginPackage(dir)
	if err != nil {
		t.Fatalf("parse plugin package: %v", err)
	}
	if ok {
		t.Fatalf("expected no plugin")
	}
}

func TestParsePluginPackageInvalidDescriptor(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "source.go", `package sample

import "github.com/bjornm82/registry/internal/plugin"

func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Kind: plugin.KindSource,
	}
}
`)

	_, _, err := parsePluginPackage(dir)
	if err == nil {
		t.Fatalf("expected descriptor error")
	}
}

func TestDescriptorFromLiteral(t *testing.T) {
	lit := parseCompositeLiteral(t, `plugin.Descriptor{
		Name: "csv",
		Kind: plugin.KindFormat,
	}`)

	name, kind, err := descriptorFromLiteral(lit)
	if err != nil {
		t.Fatalf("descriptor from literal: %v", err)
	}
	if name != "csv" || kind != "format" {
		t.Fatalf("unexpected descriptor: %s/%s", kind, name)
	}
}

func TestPluginKindRejectsUnknown(t *testing.T) {
	expr, err := parser.ParseExpr("plugin.KindUnknown")
	if err != nil {
		t.Fatalf("parse expr: %v", err)
	}

	if _, ok := pluginKind(expr); ok {
		t.Fatalf("expected unknown kind to be rejected")
	}
}

func TestGenerateSource(t *testing.T) {
	source := generateSource([]pluginPackage{
		{
			ImportPath: "github.com/bjornm82/registry/internal/plugins/csv",
			Name:       "csv",
			Kind:       "format",
		},
	})

	if !strings.Contains(source, "plugin0.Descriptor()") {
		t.Fatalf("missing descriptor call:\n%s", source)
	}
	if !strings.Contains(source, "DO NOT EDIT") {
		t.Fatalf("missing generated marker:\n%s", source)
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func parseCompositeLiteral(t *testing.T, src string) *ast.CompositeLit {
	t.Helper()

	expr, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatalf("parse expression: %v", err)
	}

	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("expected composite literal, got %T", expr)
	}

	return lit
}
