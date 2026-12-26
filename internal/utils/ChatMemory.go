package utils

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/yuriygr/go-chivandez/internal/models"
)

// ChatMemory для хранения сообщений чата в Redis
type ChatMemory struct {
	client  redis.UniversalClient
	maxSize int
	key     string
}

// NewChatMemory создаёт новый кольцевой буфер
func NewChatMemory(client *redis.UniversalClient, key string, maxSize int) *ChatMemory {
	return &ChatMemory{
		client:  *client,
		maxSize: maxSize,
		key:     key,
	}
}

// Push добавляет новое сообщение в буфер
func (b *ChatMemory) Push(ctx context.Context, msg models.ChatMessage) error {
	// Устанавливаем время, если не задано
	if msg.Time == "" {
		msg.Time = time.Now().UTC().Format(time.RFC3339)
	}

	// Сериализуем структуру в JSON
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// Добавляем в конец списка
	if err := b.client.RPush(ctx, b.key, data).Err(); err != nil {
		return err
	}

	// Обрезаем список, оставляя последние maxSize элементов
	return b.client.LTrim(ctx, b.key, int64(-b.maxSize), -1).Err()
}

// GetAll возвращает все сообщения из буфера
func (b *ChatMemory) GetAll(ctx context.Context) ([]models.ChatMessage, error) {
	// Получаем все элементы
	items, err := b.client.LRange(ctx, b.key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	// Десериализуем JSON в []ChatMessage
	messages := make([]models.ChatMessage, 0, len(items))
	for _, item := range items {
		var msg models.ChatMessage
		if err := json.Unmarshal([]byte(item), &msg); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// Size возвращает количество сообщений в буфере
func (b *ChatMemory) Size(ctx context.Context) (int64, error) {
	return b.client.LLen(ctx, b.key).Result()
}

// Clear очищает буфер
func (b *ChatMemory) Clear(ctx context.Context) error {
	_, err := b.client.Del(ctx, b.key).Result()
	return err
}
