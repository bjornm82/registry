package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParsePluginPackage(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "source.go", "package sample\n\n"+
		"import \"github.com/bjornm82/registry/internal/plugin\"\n\n"+
		"// Config configures the sample source.\n"+
		"type Config struct {\n"+
		"	Path string `json:\"path\" jsonschema:\"minLength=1\" jsonschema_description:\"The path to read.\"`\n"+
		"	Mode string `json:\"mode,omitempty\"`\n"+
		"}\n\n"+
		"func Descriptor() plugin.Descriptor {\n"+
		"	return plugin.Descriptor{\n"+
		"		Name:   \"sample\",\n"+
		"		Kind:   plugin.KindSource,\n"+
		"		Config: Config{},\n"+
		"		New:    New,\n"+
		"	}\n"+
		"}\n")

	descriptor, ok, err := parsePluginPackage(dir)
	if err != nil {
		t.Fatalf("parse plugin package: %v", err)
	}
	if !ok {
		t.Fatalf("expected descriptor")
	}
	if descriptor.Name != "sample" || descriptor.Kind != "source" {
		t.Fatalf("unexpected descriptor: %#v", descriptor)
	}
	if descriptor.ConfigName != "Config" || descriptor.ConfigDef == "" {
		t.Fatalf("expected config definition, got %#v", descriptor)
	}

	properties := descriptor.Config["properties"].(map[string]any)
	pathSchema := properties["path"].(map[string]any)
	if pathSchema["type"] != "string" || pathSchema["minLength"] != 1 {
		t.Fatalf("unexpected path schema: %#v", pathSchema)
	}

	required := descriptor.Config["required"].([]string)
	if !reflect.DeepEqual(required, []string{"path"}) {
		t.Fatalf("unexpected required fields: %#v", required)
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
		t.Fatalf("expected no descriptor")
	}
}

func TestParsePluginPackageMissingConfigType(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "source.go", "package sample\n\n"+
		"import \"github.com/bjornm82/registry/internal/plugin\"\n\n"+
		"func Descriptor() plugin.Descriptor {\n"+
		"	return plugin.Descriptor{\n"+
		"		Name: \"sample\",\n"+
		"		Kind: plugin.KindSource,\n"+
		"		Config: Missing{},\n"+
		"	}\n"+
		"}\n")

	_, _, err := parsePluginPackage(dir)
	if err == nil {
		t.Fatalf("expected missing config error")
	}
}

func TestDescriptorFromLiteral(t *testing.T) {
	expr := parseCompositeLiteral(t, `plugin.Descriptor{
		Name: "csv",
		Kind: plugin.KindFormat,
		Config: Config{},
	}`)

	descriptor, err := descriptorFromLiteral(expr)
	if err != nil {
		t.Fatalf("descriptor from literal: %v", err)
	}

	if descriptor.Name != "csv" || descriptor.Kind != "format" || descriptor.ConfigName != "Config" {
		t.Fatalf("unexpected descriptor: %#v", descriptor)
	}
}

func TestSchemaFromStruct(t *testing.T) {
	typeSpec := parseTypeSpec(t, "package sample\n"+
		"// Config configures sample.\n"+
		"type Config struct {\n"+
		"	Name string `json:\"name\" jsonschema:\"minLength=1\" jsonschema_description:\"The name.\"`\n"+
		"	Skip string `json:\"skip,omitempty\"`\n"+
		"	Ignored string `json:\"-\"`\n"+
		"}")

	schema, err := schemaFromStruct(typeSpec)
	if err != nil {
		t.Fatalf("schema from struct: %v", err)
	}

	properties := schema["properties"].(map[string]any)
	if _, ok := properties["ignored"]; ok {
		t.Fatalf("ignored field was included")
	}
	if properties["name"].(map[string]any)["description"] != "The name." {
		t.Fatalf("missing field description: %#v", properties["name"])
	}
	if !reflect.DeepEqual(schema["required"], []string{"name"}) {
		t.Fatalf("unexpected required fields: %#v", schema["required"])
	}
}

func TestSchemaFromStructRejectsUnsupportedType(t *testing.T) {
	typeSpec := parseTypeSpec(t, "package sample\n"+
		"type Config struct {\n"+
		"	Values []string `json:\"values\"`\n"+
		"}")

	if _, err := schemaFromStruct(typeSpec); err == nil {
		t.Fatalf("expected unsupported type error")
	}
}

func TestJSONFieldNameDefaults(t *testing.T) {
	typeSpec := parseTypeSpec(t, "package sample\n"+
		"type Config struct {\n"+
		"	DisplayName string\n"+
		"}")

	schema, err := schemaFromStruct(typeSpec)
	if err != nil {
		t.Fatalf("schema from struct: %v", err)
	}

	properties := schema["properties"].(map[string]any)
	if _, ok := properties["displayName"]; !ok {
		t.Fatalf("expected displayName property, got %#v", properties)
	}
}

func TestOperatorSchema(t *testing.T) {
	schema := operatorSchema([]pluginDescriptor{
		{
			Name:      "csv",
			Kind:      "format",
			ConfigDef: "internal.plugins.csv.Config",
		},
	})

	variants := schema["oneOf"].([]any)
	if len(variants) != 1 {
		t.Fatalf("expected one variant, got %d", len(variants))
	}

	variant := variants[0].(map[string]any)
	properties := variant["properties"].(map[string]any)
	if properties["kind"].(map[string]any)["const"] != "format" {
		t.Fatalf("unexpected kind schema: %#v", properties["kind"])
	}
	if properties["config"].(map[string]any)["$ref"] != "#/$defs/internal.plugins.csv.Config" {
		t.Fatalf("unexpected config ref: %#v", properties["config"])
	}
}

func TestOperatorSchemaFallsBackToGenericConfig(t *testing.T) {
	schema := operatorSchema([]pluginDescriptor{
		{
			Name: "custom",
			Kind: "source",
		},
	})

	variant := schema["oneOf"].([]any)[0].(map[string]any)
	properties := variant["properties"].(map[string]any)
	if properties["config"].(map[string]any)["$ref"] != "#/$defs/internal.plugin.Config" {
		t.Fatalf("unexpected config ref: %#v", properties["config"])
	}
}

func TestLowerFirstEmpty(t *testing.T) {
	if got := lowerFirst(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestWritePipelineSchema(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get cwd: %v", err)
	}
	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir temp: %v", err)
	}
	defer os.Chdir(oldDir)

	if err := os.Mkdir(outputDir, 0o755); err != nil {
		t.Fatalf("make output dir: %v", err)
	}

	err = writePipelineSchema([]pluginDescriptor{
		{
			Name:      "csv",
			Kind:      "format",
			ConfigDef: "internal.plugins.csv.Config",
			Config: map[string]any{
				"type": "object",
			},
		},
	})
	if err != nil {
		t.Fatalf("write pipeline schema: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(outputDir, "pipeline.schema.json"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	if schema["$ref"] != "#/$defs/internal.runtime.Pipeline" {
		t.Fatalf("unexpected root ref: %#v", schema["$ref"])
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

func parseTypeSpec(t *testing.T, src string) *ast.TypeSpec {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "config.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse file: %v", err)
	}

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if ok {
				return typeSpec
			}
		}
	}

	t.Fatalf("type spec not found")
	return nil
}
