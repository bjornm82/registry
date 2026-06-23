// Package main generates the JSON Schema for registry pipelines.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	modulePath = "github.com/bjornm82/registry"
	outputDir  = "schemas"
	pluginsDir = "internal/plugins"
)

type pluginDescriptor struct {
	Name       string
	Kind       string
	ConfigName string
	ConfigDef  string
	Config     map[string]any
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	descriptors, err := discoverPlugins()
	if err != nil {
		return err
	}

	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("clean output directory: %w", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	return writePipelineSchema(descriptors)
}

func discoverPlugins() ([]pluginDescriptor, error) {
	var descriptors []pluginDescriptor

	err := filepath.WalkDir(pluginsDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() || path == pluginsDir {
			return nil
		}

		descriptor, ok, err := parsePluginPackage(path)
		if err != nil {
			return err
		}
		if ok {
			descriptors = append(descriptors, descriptor)
		}

		return filepath.SkipDir
	})
	if err != nil {
		return nil, fmt.Errorf("discover plugin packages: %w", err)
	}

	sort.Slice(descriptors, func(i, j int) bool {
		if descriptors[i].Kind != descriptors[j].Kind {
			return descriptors[i].Kind < descriptors[j].Kind
		}
		return descriptors[i].Name < descriptors[j].Name
	})

	return descriptors, nil
}

func parsePluginPackage(dir string) (pluginDescriptor, bool, error) {
	files, err := parsePackageFiles(dir)
	if err != nil {
		return pluginDescriptor{}, false, err
	}

	types := collectTypes(files)

	descriptor, ok, err := parseDescriptor(files)
	if err != nil {
		return pluginDescriptor{}, false, fmt.Errorf("parse descriptor in %s: %w", dir, err)
	}
	if !ok {
		return pluginDescriptor{}, false, nil
	}

	if descriptor.ConfigName != "" {
		configType, ok := types[descriptor.ConfigName]
		if !ok {
			return pluginDescriptor{}, false, fmt.Errorf("%s descriptor references missing config type %s", dir, descriptor.ConfigName)
		}

		definition := definitionName(dir, descriptor.ConfigName)
		config, err := schemaFromStruct(configType)
		if err != nil {
			return pluginDescriptor{}, false, fmt.Errorf("build config schema for %s: %w", dir, err)
		}

		descriptor.ConfigDef = definition
		descriptor.Config = config
	}

	return descriptor, true, nil
}

func parsePackageFiles(dir string) ([]*ast.File, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}

	var files []*ast.File
	var packageName string

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}

		if packageName == "" {
			packageName = file.Name.Name
		} else if file.Name.Name != packageName {
			return nil, fmt.Errorf("%s contains multiple packages", dir)
		}

		files = append(files, file)
	}

	return files, nil
}

func collectTypes(files []*ast.File) map[string]*ast.TypeSpec {
	types := make(map[string]*ast.TypeSpec)

	for _, file := range files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if ok {
					types[typeSpec.Name.Name] = typeSpec
				}
			}
		}
	}

	return types
}

func parseDescriptor(files []*ast.File) (pluginDescriptor, bool, error) {
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "Descriptor" || fn.Body == nil {
				continue
			}

			return descriptorFromFunc(fn)
		}
	}

	return pluginDescriptor{}, false, nil
}

func descriptorFromFunc(fn *ast.FuncDecl) (pluginDescriptor, bool, error) {
	for _, stmt := range fn.Body.List {
		ret, ok := stmt.(*ast.ReturnStmt)
		if !ok {
			continue
		}

		for _, result := range ret.Results {
			lit, ok := result.(*ast.CompositeLit)
			if !ok {
				continue
			}

			descriptor, err := descriptorFromLiteral(lit)
			return descriptor, true, err
		}
	}

	return pluginDescriptor{}, false, nil
}

func descriptorFromLiteral(lit *ast.CompositeLit) (pluginDescriptor, error) {
	var descriptor pluginDescriptor

	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}

		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}

		switch key.Name {
		case "Name":
			name, ok := stringLiteral(kv.Value)
			if !ok {
				return pluginDescriptor{}, fmt.Errorf("name must be a string literal")
			}
			descriptor.Name = name
		case "Kind":
			kind, ok := pluginKind(kv.Value)
			if !ok {
				return pluginDescriptor{}, fmt.Errorf("kind must be a plugin.Kind selector")
			}
			descriptor.Kind = kind
		case "Config":
			descriptor.ConfigName, _ = configTypeName(kv.Value)
		}
	}

	if descriptor.Name == "" {
		return pluginDescriptor{}, fmt.Errorf("missing Name")
	}
	if descriptor.Kind == "" {
		return pluginDescriptor{}, fmt.Errorf("missing Kind")
	}

	return descriptor, nil
}

func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}

	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

func pluginKind(expr ast.Expr) (string, bool) {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	switch selector.Sel.Name {
	case "KindSource":
		return "source", true
	case "KindSink":
		return "sink", true
	case "KindFormat":
		return "format", true
	default:
		return "", false
	}
}

func configTypeName(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return "", false
	}

	ident, ok := lit.Type.(*ast.Ident)
	if !ok {
		return "", false
	}

	return ident.Name, true
}

func schemaFromStruct(typeSpec *ast.TypeSpec) (map[string]any, error) {
	structType, ok := typeSpec.Type.(*ast.StructType)
	if !ok {
		return nil, fmt.Errorf("%s is not a struct", typeSpec.Name.Name)
	}

	properties := make(map[string]any)
	var required []string

	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			continue
		}

		for _, name := range field.Names {
			if !name.IsExported() {
				continue
			}

			jsonName, omitempty := jsonFieldName(field, name.Name)
			if jsonName == "-" {
				continue
			}

			property, err := schemaFromField(field)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", typeSpec.Name.Name, name.Name, err)
			}

			properties[jsonName] = property
			if !omitempty {
				required = append(required, jsonName)
			}
		}
	}

	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		sort.Strings(required)
		schema["required"] = required
	}
	if typeSpec.Doc != nil {
		schema["description"] = strings.TrimSpace(typeSpec.Doc.Text())
	}

	return schema, nil
}

func jsonFieldName(field *ast.Field, fallback string) (string, bool) {
	tag := structTag(field)
	jsonTag := tagValue(tag, "json")
	if jsonTag == "" {
		return lowerFirst(fallback), false
	}

	parts := strings.Split(jsonTag, ",")
	if parts[0] == "" {
		parts[0] = lowerFirst(fallback)
	}

	return parts[0], contains(parts[1:], "omitempty")
}

func schemaFromField(field *ast.Field) (map[string]any, error) {
	schema := map[string]any{}

	switch typeName(field.Type) {
	case "string":
		schema["type"] = "string"
	case "bool":
		schema["type"] = "boolean"
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		schema["type"] = "integer"
	case "float32", "float64":
		schema["type"] = "number"
	default:
		return nil, fmt.Errorf("unsupported field type")
	}

	tag := structTag(field)
	if description := tagValue(tag, "jsonschema_description"); description != "" {
		schema["description"] = description
	}
	applyJSONSchemaTag(schema, tagValue(tag, "jsonschema"))

	return schema, nil
}

func typeName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	default:
		return ""
	}
}

func applyJSONSchemaTag(schema map[string]any, tag string) {
	for _, part := range strings.Split(tag, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}

		switch key {
		case "minLength", "maxLength":
			number, err := strconv.Atoi(value)
			if err == nil {
				schema[key] = number
			}
		case "enum":
			values, _ := schema["enum"].([]any)
			schema["enum"] = append(values, value)
		}
	}
}

func structTag(field *ast.Field) string {
	if field.Tag == nil {
		return ""
	}

	tag, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return ""
	}

	return tag
}

func tagValue(tag string, key string) string {
	prefix := key + `:"`
	start := strings.Index(tag, prefix)
	if start < 0 {
		return ""
	}

	valueStart := start + len(prefix)
	valueEnd := strings.IndexByte(tag[valueStart:], '"')
	if valueEnd < 0 {
		return ""
	}

	return tag[valueStart : valueStart+valueEnd]
}

func writePipelineSchema(descriptors []pluginDescriptor) error {
	const name = "pipeline"

	definitions := map[string]any{
		"internal.runtime.Pipeline": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"description":          "Pipeline defines an ordered set of operators used by a runtime workflow.",
			"required":             []string{"operators"},
			"properties": map[string]any{
				"operators": map[string]any{
					"type":        "array",
					"minItems":    1,
					"description": "Contains the source, format, sink, and other operators in the pipeline.",
					"items": map[string]any{
						"$ref": "#/$defs/internal.runtime.OperatorConfig",
					},
				},
			},
		},
		"internal.runtime.OperatorConfig": operatorSchema(descriptors),
	}

	for _, descriptor := range descriptors {
		if descriptor.ConfigDef != "" {
			definitions[descriptor.ConfigDef] = descriptor.Config
		}
	}

	schema := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"$id":     "https://github.com/bjornm82/registry/schemas/" + name + ".schema.json",
		"$ref":    "#/$defs/internal.runtime.Pipeline",
		"title":   "Registry Pipeline",
		"$defs":   definitions,
	}

	path := filepath.Join(outputDir, name+".schema.json")
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(schema); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

func operatorSchema(descriptors []pluginDescriptor) map[string]any {
	var variants []any

	for _, descriptor := range descriptors {
		configRef := "#/$defs/internal.plugin.Config"
		if descriptor.ConfigDef != "" {
			configRef = "#/$defs/" + descriptor.ConfigDef
		}

		variants = append(variants, map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"description":          fmt.Sprintf("%s/%s operator configuration.", descriptor.Kind, descriptor.Name),
			"required":             []string{"kind", "name", "config"},
			"properties": map[string]any{
				"kind": map[string]any{
					"type":        "string",
					"const":       descriptor.Kind,
					"description": "Kind is the role provided by the selected plugin.",
				},
				"name": map[string]any{
					"type":        "string",
					"const":       descriptor.Name,
					"description": "Name is the registered plugin name.",
				},
				"config": map[string]any{
					"$ref":        configRef,
					"description": "Config contains plugin-specific settings.",
				},
			},
		})
	}

	return map[string]any{
		"oneOf":       variants,
		"description": "OperatorConfig selects a plugin and provides its configuration.",
	}
}

func definitionName(dir string, typeName string) string {
	pkg := strings.TrimPrefix(filepath.ToSlash(dir), pluginsDir+"/")
	pkg = strings.ReplaceAll(pkg, "/", ".")
	return "internal.plugins." + pkg + "." + typeName
}

func lowerFirst(value string) string {
	if value == "" {
		return ""
	}

	runes := []rune(value)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func contains(values []string, needle string) bool {
	return slices.Contains(values, needle)
}
