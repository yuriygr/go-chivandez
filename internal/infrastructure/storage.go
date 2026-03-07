package infrastructure

import (
	"time"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// NewStorage - Создаем экземпляр хранилища
func NewStorage(config *Config, logger *zap.Logger) (db *sqlx.DB, err error) {
	db, err = sqlx.Connect(config.Storage.Driver, config.Storage.DSN)
	if err != nil {
		return
	}

	db.SetConnMaxLifetime(time.Hour)
	db.SetMaxOpenConns(config.Storage.MaxOpenConns)

	// Unsafe becouse i sleep
	return db.Unsafe(), err
}
