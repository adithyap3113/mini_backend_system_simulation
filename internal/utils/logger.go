package utils

import (
	"go.uber.org/zap"
)

// Logger is the application-wide structured logger.
var Logger *zap.Logger

// Sugar is the sugared logger for convenience logging.
var Sugar *zap.SugaredLogger

// InitLogger initializes the global zap logger based on the environment level.
func InitLogger(level string) error {
	var cfg zap.Config
	if level == "development" {
		cfg = zap.NewDevelopmentConfig()
	} else {
		cfg = zap.NewProductionConfig()
	}

	var err error
	Logger, err = cfg.Build()
	if err != nil {
		return err
	}
	Sugar = Logger.Sugar()
	return nil
}

// Sync flushes any buffered log entries. Should be called before shutdown.
func Sync() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}
