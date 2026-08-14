package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Logger struct {
	*slog.Logger

	appFile   *os.File
	errorFile *os.File
}

func New(logDir string) (*Logger, error) {
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	appFile, err := os.OpenFile(
		filepath.Join(logDir, "app.log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return nil, err
	}

	errorFile, err := os.OpenFile(
		filepath.Join(logDir, "error.log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		appFile.Close()
		return nil, err
	}

	writer := io.MultiWriter(
		os.Stdout,
		appFile,
	)

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return &Logger{
		Logger:    slog.New(handler),
		appFile:   appFile,
		errorFile: errorFile,
	}, nil
}

func (l *Logger) Close() error {
	if err := l.appFile.Close(); err != nil {
		return err
	}

	return l.errorFile.Close()
}