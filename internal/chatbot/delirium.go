package chatbot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"
	"github.com/yuriygr/go-chivandez/internal/models"
	"go.uber.org/zap"
)

var statusCodeRe = regexp.MustCompile(`status code:\s*(\d{3})`)

// BuildSystemPrompt -
func (b *Chatbot) BuildSystemPrompt(data models.SystemPromptProps) (string, error) {
	t := template.New("system")

	t, err := t.Parse(b.SystemPrompt)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// GenerateMessage - Генерирует сообщение
func (b *Chatbot) GenerateMessage(ctx context.Context, messages []models.ChatMessage) (string, error) {
	var stream_status string
	var stream_game string

	if streams := b.GetStream(b.Settings.Channel); len(streams) > 0 {
		stream_status = "Онлайн"
		stream_game = streams[0].GameName
	} else {
		stream_status = "Оффлайн"
		stream_game = ""
	}

	// Заполняем историю
	historyPrompt := make([]openai.ChatCompletionMessage, 0, len(messages))
	for _, msg := range messages {
		historyPrompt = append(historyPrompt, openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: fmt.Sprintf("@%s: %s", msg.Username, msg.Message),
		})
	}

	// Системный промпт
	systemPrompt, err := b.BuildSystemPrompt(models.SystemPromptProps{
		StreamerUsername: b.Settings.Channel,
		StreamStatus:     stream_status,
		StreamGame:       stream_game,

		BotUsername:     b.Credentials.UserName,
		SystemRole:      b.Settings.SystemRole,
		CharacterPrompt: b.Character.Prompt,
		MaxLength:       340,
		Now:             time.Now().Format(time.RFC3339),
	})
	if err != nil {
		b.logger.Error("cannot build system prompt", zap.Error(err))
		return "", fmt.Errorf("build system prompt: %w", err)
	}

	resp, err := b.OpenAI.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: b.Platform.Model,

		Temperature:      b.Character.Temperature,
		TopP:             b.Character.TopP,
		FrequencyPenalty: b.Character.FrequencyPenalty,
		PresencePenalty:  b.Character.PresencePenalty,
		MaxTokens:        b.Character.MaxTokens,

		Messages: append([]openai.ChatCompletionMessage{{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemPrompt,
		}}, historyPrompt...),
	})

	if err != nil {
		b.logger.Error("openai request failed", zap.Error(err))

		match := statusCodeRe.FindStringSubmatch(fmt.Sprint(err))
		if len(match) > 1 {
			return "", fmt.Errorf("код ошибки %s", match[1])
		}
		return "", fmt.Errorf("llm: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", errors.New("no choices returned")
	}

	b.logger.Debug("generated message",
		zap.String("content", resp.Choices[0].Message.Content),
		zap.Int("choices_count", len(resp.Choices)),
	)

	return strings.TrimPrefix(resp.Choices[0].Message.Content, fmt.Sprintf("@%s: ", b.Credentials.UserName)), nil
}
