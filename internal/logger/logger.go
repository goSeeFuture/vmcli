// internal/logger/logger.go
package logger

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/user/vmcli/internal/config"
)

func InitLogger() error {
	if err := config.EnsureConfigDir(); err != nil {
		return err
	}

	logFile := filepath.Join(config.GetConfigDir(), "logs", "vmcli.log")
	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	handler := slog.NewJSONHandler(file, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return nil
}
