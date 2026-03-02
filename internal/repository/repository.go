package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/yuriygr/go-chivandez/internal/models"
)

// Repository - Репозиторий
type Repository struct {
	Storage *sqlx.DB
}

// NewRepository - Новый репозиторий
func NewRepository(storage *sqlx.DB) *Repository {
	return &Repository{storage}
}

// GetBotSettings - Получаем настройки бота
func (r *Repository) GetBotSettings(instance string) (settings models.BotSettings, err error) {
	nstmt, err := r.Storage.Preparex(selectBotSettings)
	if err != nil {
		return
	}

	defer nstmt.Close()

	if err = nstmt.Get(&settings, instance); err != nil {
		return
	}

	return
}

// GetBotCredentials - Получаем настройки бота
func (r *Repository) GetBotCredentials(instance string) (credentials models.BotCredentials, err error) {
	nstmt, err := r.Storage.Preparex(selectBotCredentials)
	if err != nil {
		return
	}

	defer nstmt.Close()

	if err = nstmt.Get(&credentials, instance); err != nil {
		return
	}

	return
}

// GetBotPlatform - Получаем платформу бота
func (r *Repository) GetBotPlatform(instance string) (platform models.Platform, err error) {
	nstmt, err := r.Storage.Preparex(selectBotPlatform)
	if err != nil {
		return
	}

	defer nstmt.Close()

	if err = nstmt.Get(&platform, instance); err != nil {
		return
	}

	return
}

// GetBotCharacter - Получаем характер бота
func (r *Repository) GetBotCharacter(instance string) (character models.BotCharacter, err error) {
	nstmt, err := r.Storage.Preparex(selectBotCharacter)
	if err != nil {
		return
	}

	defer nstmt.Close()

	if err = nstmt.Get(&character, instance); err != nil {
		return
	}

	return
}

// Точечное изменение настроек

// ChangeCharacter -
func (r *Repository) ChangeCharacter(character models.BotCharacter) error {
	if _, err := r.Storage.NamedExec(changeBotCharacter, character); err != nil {
		return err
	}

	return nil
}
