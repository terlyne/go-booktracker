package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/terlyne/go-booktracker/internal/config"
)

type Logger struct {
	file *os.File
	*slog.Logger
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func New(cfg *config.Config) (*Logger, error) {
	var (
		handler slog.Handler
		file    *os.File
	)

	switch cfg.Logging.Level {
	case "local":
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	case "dev":
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	case "prod":
		file, err := openLogsFile(cfg.Logging.FilePath)
		if err != nil {
			return nil, err
		}
		output := io.MultiWriter(os.Stdout, file) // writing in stdout and file, comfortable for debugging
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelError})
	default:
		return nil, fmt.Errorf("undefined level of logging: %s", cfg.Logging.Level)
	}

	return &Logger{file: file, Logger: slog.New(handler)}, nil
}

func openLogsFile(filePath string) (*os.File, error) {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("error to open log file %s: %w", filePath, err)
	}

	return file, nil
}
