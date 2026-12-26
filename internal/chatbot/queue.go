package chatbot

import (
	"context"
	"fmt"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gempir/go-twitch-irc/v4"
	"github.com/yuriygr/go-chivandez/internal/models"
	"go.uber.org/zap"
)

type GenerateRequest struct {
	Trigger models.ChatMessage
	Msg     twitch.PrivateMessage
}

type GenerateQueue struct {
	mu     sync.Mutex
	items  []GenerateRequest
	notify chan struct{}
}

func NewGenerateQueue() *GenerateQueue {
	return &GenerateQueue{
		notify: make(chan struct{}, 1),
	}
}

// Push добавляет запрос в очередь и будит воркер
func (q *GenerateQueue) Push(req GenerateRequest) {
	q.mu.Lock()
	q.items = append(q.items, req)
	q.mu.Unlock()

	select {
	case q.notify <- struct{}{}:
	default:
	}
}

func (q *GenerateQueue) pop() (GenerateRequest, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.items) == 0 {
		return GenerateRequest{}, false
	}

	req := q.items[0]
	q.items = q.items[1:]
	return req, true
}

func (q *GenerateQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}

// StartQueue запускает воркер очереди, останавливается по ctx.
// Запускать через go myBot.StartQueue(ctx).
func (b *Chatbot) StartQueue(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.Queue.notify:
			// Вычитываем всё что накопилось за время генерации
			for {
				req, ok := b.Queue.pop()
				if !ok {
					break
				}
				b.logger.Debug("processing request",
					zap.String("user", req.Trigger.Username),
					zap.Int("queue_len", b.Queue.Len()),
				)
				b.processRequest(req)
			}
		}
	}
}

func (b *Chatbot) processRequest(req GenerateRequest) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Берём актуальную историю прямо перед генерацией —
	// пока запрос ждал в очереди чат продолжал жить
	messages, err := b.ShortMemory.GetAll(ctx)
	if err != nil {
		b.logger.Warn("cannot get memory", zap.Error(err))
	}

	response, err := b.GenerateMessage(ctx, messages, req.Trigger)
	if err != nil {
		b.logger.Warn("generate failed", zap.Error(err))
		b.Reply(ctx, req.Msg, err.Error())
		return
	}

	if response == "" {
		b.Reply(ctx, req.Msg, "Ничего в голову не приходит, сорян Starege")
		return
	}

	if utf8.RuneCountInString(response) > 500 {
		b.logger.Debug("response too long",
			zap.Int("len", utf8.RuneCountInString(response)),
		)
		b.Reply(ctx, req.Msg, fmt.Sprintf("Я много что могу сказать (примерно %d символов), но Твитч против, давай еще раз спроси меня об этой херне", utf8.RuneCountInString(response)))
		return
	}

	b.Reply(ctx, req.Msg, response)
}
