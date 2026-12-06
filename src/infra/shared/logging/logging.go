package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/dkasemodel/account/src/infra/shared/config"
)

var logger *slog.Logger

var (
	LOG_LEVEL            = ""
	LOG_OUTPUT io.Writer = os.Stdout
)

func Initialize() {
	logger = slog.New(createLogHandler())
}

func createLogHandler() slog.Handler {
	var logLevel slog.Level = slog.LevelInfo
	if config.DEBUG {
		logLevel = slog.LevelDebug
	}

	opts := &slog.HandlerOptions{Level: logLevel}
	return slog.NewTextHandler(LOG_OUTPUT, opts)
}

func Info(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	logger.Info(msg)
}

func Fatal(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	logger.Error(msg)
	panic(msg)
}

func Error(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	logger.Error(msg)
}

func Warn(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	logger.Warn(msg)
}

func Debug(message string, args ...any) {
	msg := fmt.Sprintf(message, args...)
	logger.Debug(msg)
}
