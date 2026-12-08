package applog

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/your-org/ai-scaffolding-project/config"
)

func TestInitWithConsole_LocalWritesConsoleAndFile(t *testing.T) {
	logFile := filepath.Join(t.TempDir(), "nested", "application.log")
	console := &bytes.Buffer{}
	restoreStandardLogger(t)

	closeLog, err := initWithConsole("local", config.LogConfig{File: logFile, MaxSizeMB: 1, MaxBackups: 1, MaxAgeDays: 1}, console)
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}
	log.Print("local log message")
	if err := closeLog(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	if !strings.Contains(console.String(), "local log message") {
		t.Fatalf("console output = %q", console.String())
	}
	contents, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(contents), "local log message") {
		t.Fatalf("file output = %q", contents)
	}
}

func TestInitWithConsole_NonLocalWritesOnlyFile(t *testing.T) {
	logFile := filepath.Join(t.TempDir(), "application.log")
	console := &bytes.Buffer{}
	restoreStandardLogger(t)

	closeLog, err := initWithConsole("production", config.LogConfig{File: logFile, MaxSizeMB: 1, MaxBackups: 1, MaxAgeDays: 1}, console)
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}
	log.Print("production log message")
	if err := closeLog(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	if console.Len() != 0 {
		t.Fatalf("console output = %q, want empty", console.String())
	}
	contents, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(contents), "production log message") {
		t.Fatalf("file output = %q", contents)
	}
}

func restoreStandardLogger(t *testing.T) {
	t.Helper()
	writer := log.Writer()
	flags := log.Flags()
	prefix := log.Prefix()
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
		log.SetPrefix(prefix)
	})
}
