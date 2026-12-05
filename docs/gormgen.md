# GORM Generator

`gormgen` is an independent Go module, following the same package-run pattern as `gsoul-dcenter`: run the directory as a package so that `gormgen.go` and `tables.go` are compiled together.

```bash
cd gormgen
GEN_DSN='app:password@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local' \
  go run ./cmd
```

By default the generated GORM models and query objects are written to `internal/infra/dal/repo/gen`. Override locations without editing source:

```bash
cd gormgen
GEN_DSN='...' go run ./cmd -out ../internal/infra/dal/repo/gen
```

Add tables to `gormgen/cmd/tables.go`. The generator maps `users` to `User`, generates JSON camel-case tags, and treats `create_time` and `update_time` as auto-managed timestamps. Do not edit generated files; change the table schema or generator settings and regenerate instead.
