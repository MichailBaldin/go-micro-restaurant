package logger

import (
	"log/slog"
	"os"

	"order-service/internal/config"

	slogmulti "github.com/samber/slog-multi"
	"gopkg.in/natefinch/lumberjack.v2"
)

var logger *slog.Logger

func Set(cfg *config.App) {
	logger = slog.New(slog.NewTextHandler(os.Stderr, nil))

	if cfg.Env == "production" {
		logRotate := &lumberjack.Logger{
			Filename:   "log/order.log",
			MaxSize:    100, // Mb
			MaxBackups: 3,
			MaxAge:     28, // days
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
