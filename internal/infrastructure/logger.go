package infrastructure

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// NewLogger - создаёт логгер с правильной настройкой под окружение
func NewLogger(config *Config) (*zap.Logger, error) {
	// Определяем уровень логирования из env или конфига
	level := zap.NewAtomicLevelAt(parseLogLevel(config.Application.Status))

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
		EncodeLevel:    zapcore.CapitalLevelEncoder, // INFO, ERROR и т.д.
		EncodeTime:     zapcore.ISO8601TimeEncoder,  // 2025-04-05T12:34:56.789Z
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder, // main.go:42
	}

	// Формат: JSON в продакшене, человекочитаемый в dev
	var encoder zapcore.Encoder
	if config.Application.Status == "development" {
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	}

	// Пути вывода
	logPath := filepath.Join(config.Application.Path, config.Logger.File)
	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	// Пишем и в файл, и в stdout/stderr (важно для Docker/K8s!)
	writers := []zapcore.WriteSyncer{file}
	if config.Application.Status == "development" {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	} else {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}

	core := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(writers...),
		level,
	)

	// Финальный логгер с caller и stacktrace на ошибках
	return zap.New(
		core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
	), nil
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
