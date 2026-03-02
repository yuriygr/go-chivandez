package infrastructure

import (
	"log"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
)

var (
	onceStorage sync.Once
	db          *sqlx.DB
	err         error
)

// NewStorage - Создаем экземпляр хранилища
func NewStorage(config *Config) *sqlx.DB {
	onceStorage.Do(func() {
		db, err = sqlx.Connect(config.Storage.Driver, config.Storage.DSN)
		if err != nil {
			log.Fatalln(err)
		}
		db.SetConnMaxLifetime(time.Hour)
		db.SetMaxOpenConns(config.Storage.MaxOpenConns)
		db.SetConnMaxIdleTime(time.Minute * 5)
	})

	// Unsafe becouse i sleep
	return db.Unsafe()
}
