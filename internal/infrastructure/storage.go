package infrastructure

import (
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type ConfigStorage struct {
	Driver       string
	DSN          string
	MaxOpenConns int
}

// NewStorage - Создаем экземпляр хранилища
func NewStorage(config *Config, logger *zap.Logger) (db *sqlx.DB, err error) {
	if config.Storage.DSN == "" {
		return nil, errors.New("DSN is empty")
	}

	db, err = sqlx.Connect(config.Storage.Driver, config.Storage.DSN)
	if err != nil {
		return
	}

	db.SetConnMaxLifetime(time.Hour)
	db.SetMaxOpenConns(config.Storage.MaxOpenConns)

	// Unsafe becouse i sleep
	return db.Unsafe(), err
}
