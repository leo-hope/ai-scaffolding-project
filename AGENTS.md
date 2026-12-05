# Repository Guidelines

## Project Structure & Module Organization

This is a Go microservice scaffold. `cmd/main.go` is the application entry point. Public gRPC contracts live in `api/proto`; generated output should be placed under `api/gen` and not edited manually. Static and dynamic configuration belong in `config/`, with translations in `config/i18n/`.

Keep business code under `internal/`: protocol entry points go in `adapter/`, use-case orchestration in `biz/`, business rules in `domain/`, and storage implementations in `infra/`. Put external-service clients behind `integration/`. Shared internal capabilities belong in `internal/common/`; only stable contracts intended for other repositories belong in `pkg/plugin/`. The independent `gormgen/` module hosts ORM generation code and its configuration.

## Build, Test, and Development Commands

Run the service locally:

```bash
go run ./cmd
```

Run all root-module tests and compile checks:

```bash
go test ./...
```

Run checks for the standalone ORM generator:

```bash
(cd gormgen && go test ./...)
```

Format changed Go files before review:

```bash
gofmt -w path/to/file.go
```

When the environment cannot write to the default Go cache, prefix commands with `GOCACHE=/private/tmp/ai-scaffolding-go-cache`.

## Coding Style & Naming Conventions

Use idiomatic Go and `gofmt`; use tabs for indentation. Name packages with short lowercase names, exported identifiers in `PascalCase`, and unexported identifiers in `camelCase`. Name source files by responsibility, such as `order_service.go` or `order_repository.go`; name tests with the corresponding `_test.go` suffix. Keep adapter DTO conversion in `internal/adapter/assembler`, rather than leaking transport models into business or domain packages.

## Testing Guidelines

Use Go's standard `testing` package. Name tests `Test<Type>_<Behavior>` (for example, `TestOrderService_CreateRejectsInvalidInput`) and prefer table-driven cases for validation and branch coverage. Add tests alongside the package under test. Exercise success, invalid-input, and external-dependency failure paths; mock dependencies through interfaces at integration boundaries.

## Commit & Pull Request Guidelines

This scaffold has no Git history yet, so use concise imperative commit subjects, optionally scoped: `feat(order): add create handler` or `fix(config): validate Nacos address`. Keep each commit focused. Pull requests should explain the change, list validation commands run, link the relevant issue, and include request/response examples for API changes. Highlight configuration, schema, or generated-code changes explicitly.

## Configuration & Security

Do not commit credentials, production DSNs, tokens, or Nacos secrets. Use environment variables or the approved dynamic-config provider, and document new configuration keys in `config/` or `docs/`.
