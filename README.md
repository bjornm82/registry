# Registry

Small Go experiment for building pipelines from explicitly registered operators.

## Prerequisites

This project uses [mise](https://mise.jdx.dev/) to pin local tooling. Mise also
installs [Task](https://taskfile.dev/) for the project commands declared in
`Taskfile.yml`.

Install mise first:

```bash
brew install mise
```

Activate mise in your shell. Choose one option.

Add it permanently for future zsh sessions:

```bash
echo 'eval "$(mise activate zsh)"' >> ~/.zshrc
```

Or activate it only for the current shell session:

```bash
eval "$(mise activate zsh)"
```

Then install the tools declared in `mise.toml`:

```bash
mise install
```

That installs the configured Go version and Task runner for this project. After
that, you can run commands through either `mise` or `task`. If you do not
activate mise in your shell, use `mise run ...` commands instead of calling
`task` or `go` directly.

## Common Commands

Run the full local check:

```bash
mise run check
```

Equivalent Task command:

```bash
task check
```

This formats the code, regenerates the plugin index, regenerates the JSON
Schema, runs tests, runs the race detector, writes coverage to `coverage.out`,
runs `go vet`, and runs the example pipeline.

Useful individual commands:

```bash
task generate
task test
task race
task coverage
task vet
task schema
task plugins
task run
```

## Pipeline

A pipeline is one JSON document with an ordered list of operators:

```json
{
  "operators": [
    {
      "kind": "source",
      "name": "s3",
      "config": {
        "bucket": "example-bucket",
        "prefix": "input/"
      }
    },
    {
      "kind": "format",
      "name": "csv",
      "config": {
        "delimiter": ","
      }
    }
  ]
}
```

Each operator is selected by `kind` and `name`. Its `config` is validated against
the config type published by that plugin descriptor.

Run the example pipeline:

```bash
task run
```

Or pass a pipeline file directly:

```bash
go run . pipeline.json
```

Without an argument, the application uses the default example config from
`internal/config`.

## Registration

Plugins are declared explicitly by their own package. There is no package-level
`init` registration and no hand-maintained central descriptor list.

Each plugin lives in its own package under `internal/plugins` and exposes a
descriptor:

```go
func Descriptor() plugin.Descriptor {
	return plugin.Descriptor{
		Name:   "csv",
		Kind:   plugin.KindFormat,
		Config: Config{},
		New:    New,
	}
}
```

The descriptor is the single source for:

- runtime construction through `New`
- plugin identity through `Name` and `Kind`
- schema generation through `Config`

The plugin does not call the registry itself. It only exposes metadata and a
factory. A generated descriptor index imports the discovered plugin packages and
exposes them to runtime code:

```go
reg, err := registry.NewWithDescriptors(plugins.Descriptors()...)
```

The generated index is the only generated Go code. The plugins themselves remain
normal hand-written Go packages.

This keeps the dependency direction simple:

- plugin packages expose descriptors
- `cmd/plugin-gen` generates the built-in descriptor index
- the registry indexes descriptors by `kind` and `name`
- the runtime asks the registry to construct operators from pipeline entries

There is no hidden registration through blank imports, package side effects, or
`init`.

Regenerate the descriptor index with:

```bash
task plugins
```

Regenerate both the plugin index and pipeline schema with:

```bash
task generate
```

## Schema

Generate the pipeline schema with:

```bash
task schema
```

This writes:

```text
schemas/pipeline.schema.json
```

The schema generator also parses the plugin source packages under
`internal/plugins` and reads their `Descriptor()` functions and `Config` structs
with Go AST.

The JSON Schema is generated from the same plugin source shape as the descriptor
index.

The generated operator schema uses `oneOf`, so every known `kind` + `name`
combination points to the right plugin config schema.

## Reflection

The project does not use custom reflection to discover plugins. Schema
generation uses Go AST parsing instead of importing plugin packages or running
plugin code.
