// Package backend holds the code generation entry point: `go generate ./...`
// (or `make gen`) regenerates everything under internal/gen.
package backend

//go:generate go tool -modfile=tools/go.mod oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml
//go:generate go tool -modfile=tools/go.mod sqlc generate
