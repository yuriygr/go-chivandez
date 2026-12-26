package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// ConfigRedis -
type ConfigRedis struct {
	Addrs []string
	Pass  string

	Host, Port string
	Network    string
	Size       int
}

// NewRedis -
func NewRedis(config *Config) (redis.UniversalClient, error) {
	client := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:    config.Redis.Addrs,
		Password: config.Redis.Pass,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return client, nil
}
