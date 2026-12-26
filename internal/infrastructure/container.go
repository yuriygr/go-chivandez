package infrastructure

import (
	"errors"
	"fmt"
	"os"

	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// Container - Структура с зависимостями.
// Знаю, знаю. Но не я такой, жизнь такая.
type Container struct {
	Config *Config
	Redis  redis.UniversalClient

	Cache   *Cache
	Logger  *zap.Logger
	Storage *sqlx.DB

	loggerCleanup func()
}

// NewContainer - Собираем зависимости
func NewContainer() (*Container, error) {
	configPath, ok := requireEnv("GORKI_PATH")
	if !ok {
		return nil, errors.New("GORKI_PATH environment variable is not set")
	}

	// 0
	cfg, err := NewConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	// 1
	logger, loggerCleanup, err := NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}

	// 2
	redis, err := NewRedis(cfg)
	if err != nil {
		return nil, fmt.Errorf("redis: %w", err)
	}

	// 3
	storage, err := NewStorage(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("storage: %w", err)
	}

	return &Container{
		Config:  cfg,
		Redis:   redis,
		Logger:  logger,
		Cache:   NewCache(redis),
		Storage: storage,

		loggerCleanup: loggerCleanup,
	}, nil
}

// Close releases all resources held by the container.
// Call it via defer in main after a successful New().
//
//	c, err := infrastructure.New()
//	if err != nil { ... }
//	defer c.Close()
func (c *Container) Close() error {
	var errs []error

	if c.Storage != nil {
		if err := c.Storage.Close(); err != nil {
			errs = append(errs, fmt.Errorf("storage: %w", err))
		}
	}

	if c.Redis != nil {
		if err := c.Redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("redis: %w", err))
		}
	}

	// Flush any buffered log entries before the process exits.
	// Sync may return a benign error on some outputs (e.g. /dev/stderr),
	// so we only append real failures.
	if c.Logger != nil {
		if err := c.Logger.Sync(); err != nil && !isNopSyncError(err) {
			errs = append(errs, fmt.Errorf("logger sync: %w", err))
		}
		// Закрываем файл и LokiWriter (flush буфера + остановка горутины)
		if c.loggerCleanup != nil {
			c.loggerCleanup()
		}
	}

	return errors.Join(errs...)
}

// requireEnv returns the value of an environment variable and whether it was set.
func requireEnv(key string) (string, bool) {
	v := os.Getenv(key)
	return v, v != ""
}

// isNopSyncError reports whether err is the known harmless "sync /dev/stderr"
// error that zap returns when the underlying writer does not support fsync.
func isNopSyncError(err error) bool {
	// syscall.ENOTTY / syscall.EINVAL are returned on Linux/macOS respectively
	// when syncing a terminal or pipe. Both are safe to ignore.
	var errno interface{ Is(error) bool }
	return errors.As(err, &errno)
}
