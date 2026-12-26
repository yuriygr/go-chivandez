package infrastructure

import (
	"github.com/go-redis/cache/v8"
	"github.com/go-redis/redis/v8"
)

// Cache - обёртка с доступом и к клиенту и к key-value store
type Cache struct {
	Client redis.UniversalClient // для Set операций, blacklist и прочего
	Store  *cache.Cache          // для JSON key-value кеша
}

// NewCache - создаём кеш на основе уже готового Redis клиента
func NewCache(client redis.UniversalClient) *Cache {
	store := cache.New(&cache.Options{
		Redis: client,
	})

	return &Cache{
		Client: client,
		Store:  store,
	}
}
