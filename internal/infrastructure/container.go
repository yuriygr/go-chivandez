package infrastructure

import (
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
func NewContainer() *Container {
	c := Container{}

	c.Config, _ = NewConfig(os.Getenv("GORKI_PATH"))
	c.Client = NewClient(c.Config)
	c.Storage = NewStorage(c.Config)
	c.Redis = NewRedis(&c.Config.Redis)
	c.Logger, _ = NewLogger(c.Config)

	return &c
}
