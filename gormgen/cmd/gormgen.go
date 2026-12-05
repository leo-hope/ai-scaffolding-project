// Command gormgen generates GORM models and type-safe query objects from MySQL tables.
// Run it as a package from the gormgen module: go run ./cmd.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

func main() {
	configPath := flag.String("config", "config/application.toml", "generator config file")
	outPath := flag.String("out", "../internal/infra/dal/repo/gen", "generated code output path")
	flag.Parse()

	dsn, err := loadDSN(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	NewGenerator(db, *outPath, tableMap).Execute()
}

// NewGenerator builds a generator with the repository's standard model conventions.
func NewGenerator(db *gorm.DB, outPath string, tables map[string]string) *gen.Generator {
	generator := gen.NewGenerator(gen.Config{
		OutPath:           outPath,
		ModelPkgPath:      "model",
		Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     true,
		FieldCoverable:    false,
		FieldSignable:     false,
		FieldWithIndexTag: false,
		FieldWithTypeTag:  true,
	})
	generator.WithJSONTagNameStrategy(jsonName)
	generator.UseDB(db)

	models := addBizTables(generator, commonFieldOpts(), tables)
	generator.ApplyInterface(func(Querier) {}, models...)
	return generator
}

// Querier adds SelectByID to every generated table query that contains an id column.
type Querier interface {
	// SELECT * FROM @@table WHERE id = @id
	SelectByID(id int64) (*gen.T, error)
}

func addBizTables(generator *gen.Generator, options []gen.ModelOpt, tables map[string]string) []interface{} {
	models := make([]interface{}, 0, len(tables))
	for table, modelName := range tables {
		models = append(models, generator.GenerateModelAs(table, modelName, options...))
	}
	return models
}

func commonFieldOpts() []gen.ModelOpt {
	return []gen.ModelOpt{
		gen.FieldGORMTag("create_time", func(tag field.GormTag) field.GormTag {
			tag.Set(field.TagKeyGormColumn, "create_time")
			tag.Set("autoCreateTime", "")
			return tag
		}),
		gen.FieldGORMTag("update_time", func(tag field.GormTag) field.GormTag {
			tag.Set(field.TagKeyGormColumn, "update_time")
			tag.Set("autoUpdateTime", "")
			return tag
		}),
	}
}

func loadDSN(configPath string) (string, error) {
	if dsn := strings.TrimSpace(os.Getenv("GEN_DSN")); dsn != "" {
		return dsn, nil
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("read generator config %q: %w", configPath, err)
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "dsn") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if found && strings.TrimSpace(key) == "dsn" {
			dsn := strings.Trim(strings.TrimSpace(value), "\"")
			if dsn != "" && !strings.Contains(dsn, "<") {
				return dsn, nil
			}
		}
	}
	return "", fmt.Errorf("set GEN_DSN or configure a non-placeholder database.dsn in %q", configPath)
}

func jsonName(column string) string {
	parts := strings.Split(column, "_")
	for index := range parts {
		if index == 0 || parts[index] == "" {
			continue
		}
		parts[index] = strings.ToUpper(parts[index][:1]) + parts[index][1:]
	}
	return strings.Join(parts, "")
}
