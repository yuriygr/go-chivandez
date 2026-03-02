package infrastructure

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

// NewRedis - Создаем экземпляр хранилища
func NewRedis(config *ConfigRedis) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", config.Host, config.Port),
	})
}
