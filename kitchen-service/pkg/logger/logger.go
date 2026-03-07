package logger

import (
	"log/slog"
	"os"

	"kitchen-service/internal/config"

	slogmulti "github.com/samber/slog-multi"
	"gopkg.in/natefinch/lumberjack.v2"
)

func Set(cfg *config.App) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	if cfg.Env == "production" {
		logRotate := &lumberjack.Logger{
			Filename:   "log/cook.log",
			MaxSize:    100,
			MaxBackups: 3,
			MaxAge:     28,
			Compress:   true,
		}

		logger = slog.New(
			slogmulti.Fanout(
				slog.NewJSONHandler(logRotate, nil),
				slog.NewTextHandler(os.Stderr, nil),
			),
		)
	}

	slog.SetDefault(logger)
}
