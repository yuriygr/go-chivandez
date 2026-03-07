package infrastructure

import (
	"errors"
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Container - Структура с зависимостями.
// Знаю, знаю. Но не я такой, жизнь такая.
type Container struct {
	Config *Config

	Client  *Client
	Storage *sqlx.DB
	Redis   *redis.Client
	Logger  *zap.Logger
}

// NewContainer - Собираем зависимости
func NewContainer() (*Container, error) {
	configPath, ok := requireEnv("GORKI_PATH")
	if !ok {
		return nil, errors.New("GORKI_PATH environment variable is not set")
	}

	c := Container{}

	c.Config, _ = NewConfig(configPath)
	c.Client = NewClient(c.Config)
	c.Storage, _ = NewStorage(c.Config, c.Logger)
	c.Redis = NewRedis(&c.Config.Redis)
	c.Logger, _ = NewLogger(c.Config)

	return &c, nil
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

	// Flush any buffered log entries before the process exits.
	// Sync may return a benign error on some outputs (e.g. /dev/stderr),
	// so we only append real failures.
	if c.Logger != nil {
		if err := c.Logger.Sync(); err != nil && !isNopSyncError(err) {
			errs = append(errs, fmt.Errorf("logger sync: %w", err))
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
