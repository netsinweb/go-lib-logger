package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Config struct {
	Path string `json:"Path"`
	File string `json:"File"`
}

func Setup(conf Config) (io.Closer, error) {
	logfilepath := filepath.Join(conf.Path, conf.File)
	logfile, err := os.OpenFile(logfilepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("could not open log file %s: %w", logfilepath, err)
	}

	logwriter := io.Writer(logfile)
	logger := slog.New(
		slog.NewTextHandler(
			logwriter,
			&slog.HandlerOptions{
				Level: slog.LevelDebug,
			},
		),
	)
	slog.SetDefault(logger)

	return logfile, nil
}
