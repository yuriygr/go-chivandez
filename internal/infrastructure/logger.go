package infrastructure

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ConfigLogger struct {
	File    string
	LokiURL string
}

// NewLogger - создаёт логгер с правильной настройкой под окружение
func NewLogger(config *Config) (*zap.Logger, func(), error) {
	// Определяем уровень логирования из env или конфига
	level := zap.NewAtomicLevelAt(parseLogLevel(config.Application.Status))

	// Закрывашки
	var closers []func()

	// Настраиваем encoder
	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder, // 2025-04-05T12:34:56.789Z
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder, // main.go:42
	}

	// Stdout: человекочитаемый в dev, JSON в prod
	var consoleEncoder zapcore.Encoder
	if config.Application.Status == "development" {
		consoleEncoder = zapcore.NewConsoleEncoder(encoderCfg)
	} else {
		consoleEncoder = zapcore.NewJSONEncoder(encoderCfg)
	}
	stdoutCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level)

	// File
	var fileCore zapcore.Core
	if config.Logger.File != "" {
		fileEncoder := zapcore.NewJSONEncoder(encoderCfg)

		logPath := filepath.Join(config.Application.Path, config.Logger.File)
		if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
			return nil, nil, err
		}

		file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, nil, err
		}

		fileCore = zapcore.NewCore(fileEncoder, zapcore.AddSync(file), level)
		closers = append(closers, func() { file.Close() })
	} else {
		fileCore = zapcore.NewNopCore()
	}

	// Loki
	var lokiCore zapcore.Core
	if config.Logger.LokiURL != "" {
		lokiEncoder := zapcore.NewJSONEncoder(encoderCfg)

		loki := newLokiWriter(config.Logger.LokiURL, config.Application.Name)

		lokiCore = zapcore.NewCore(lokiEncoder, zapcore.AddSync(loki), level)

		closers = append(closers, func() { loki.Close() })
	} else {
		lokiCore = zapcore.NewNopCore()
	}

	cleanup := func() {
		for _, close := range closers {
			close()
		}
	}

	// Финальный логгер с caller и stacktrace на ошибках
	return zap.New(
		zapcore.NewTee(fileCore, lokiCore, stdoutCore),
		zap.AddCaller(),
		zap.AddCallerSkip(0),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.Fields(zap.String("service", config.Application.Name)),
	), cleanup, nil
}

// Вспомогательная функция для уровня логирования
func parseLogLevel(env string) zapcore.Level {
	switch env {
	case "development", "dev", "local":
		return zapcore.DebugLevel
	case "staging":
		return zapcore.InfoLevel
	case "production", "prod":
		return zapcore.InfoLevel
	default:
		return zapcore.InfoLevel
	}
}
