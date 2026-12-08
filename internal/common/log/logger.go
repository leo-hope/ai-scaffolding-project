// Package applog configures the application logger and exposes a minimal logging interface.
package applog

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/your-org/ai-scaffolding-project/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger interface {
	Info(context.Context, string, ...any)
	Error(context.Context, string, ...any)
}

type standardLogger struct{}

// Default returns a Logger backed by the configured standard-library logger.
func Default() Logger { return standardLogger{} }

func (standardLogger) Info(_ context.Context, message string, args ...any) {
	log.Printf("INFO "+message, args...)
}

func (standardLogger) Error(_ context.Context, message string, args ...any) {
	log.Printf("ERROR "+message, args...)
}

// Init configures the global standard-library logger. Local logs go to stdout and
// the rolling file; every other environment writes only to the rolling file.
func Init(environment string, settings config.LogConfig) (func() error, error) {
	return initWithConsole(environment, settings, os.Stdout)
}

func initWithConsole(environment string, settings config.LogConfig, console io.Writer) (func() error, error) {
	if err := settings.Validate(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(settings.File), 0o755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	file := &lumberjack.Logger{
		Filename:   settings.File,
		MaxSize:    settings.MaxSizeMB,
		MaxBackups: settings.MaxBackups,
		MaxAge:     settings.MaxAgeDays,
		Compress:   settings.Compress,
	}
	var output io.Writer = file
	if strings.EqualFold(strings.TrimSpace(environment), "local") {
		output = io.MultiWriter(console, file)
	}
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.LUTC | log.Lshortfile)
	log.SetOutput(output)
	return file.Close, nil
}
