package chatbot

import (
	"context"

	"github.com/yuriygr/go-chivandez/internal/models"
	"go.uber.org/zap"
)

// SetupLongTermMemory -

// ShortMemorySize - Длинна кратковременной памяти
func (b *Chatbot) ShortMemorySize(ctx context.Context) int64 {
	if b.ShortMemory == nil {
		return 0
	}

	size, err := b.ShortMemory.Size(ctx)
	if err != nil {
		b.logger.Error("cannot get short memory size", zap.Error(err))
		return 0
	}

	return size
}

// ClearShortMemory - Очистка кратковременной памяти
func (b *Chatbot) ClearShortMemory(ctx context.Context) bool {
	if b.ShortMemory == nil {
		return false
	}

	if err := b.ShortMemory.Clear(ctx); err != nil {
		b.logger.Error("failed to clear short memory", zap.Error(err))
		return false
	}

	return true
}

// RememberWhatUserSay - Запоминает что говорил пользователь
func (b *Chatbot) RememberWhatUserSay(ctx context.Context, username, message, role string) {
	if b.ShortMemory == nil {
		return
	}

	b.ShortMemory.Push(ctx, models.ChatMessage{
		Username: username,
		Message:  message,
		Role:     role,
	})
}
