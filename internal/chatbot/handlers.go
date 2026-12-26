package chatbot

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/gempir/go-twitch-irc/v4"
)

// AddGlobalCommand - Добавляет команду в список обработчиков
func (b *Chatbot) AddGlobalCommand(names []string, handler CommandHandler) CommandBuilder {
	for _, name := range names {
		b.globalCommandHandlers[name] = handler
	}

	return CommandBuilder{names}
}

// AddCommand - Добавляет команду в список обработчиков
func (b *Chatbot) AddCommand(names []string, handler CommandHandler) CommandBuilder {
	for _, name := range names {
		b.commandHandlers[name] = handler
	}

	return CommandBuilder{names}
}

// GetCommands - Получает список доступных команд через разделитель
func (b *Chatbot) GetCommands(sep string) string {
	var commands []string

	for k := range b.commandHandlers {
		commands = append(commands, k)
	}

	sort.Strings(commands)

	return strings.Join(commands, sep)
}

// JoinEvent -
func (b *Chatbot) JoinEvent(handler func(twitch.UserJoinMessage)) {
	b.OnJoinEvent = handler
}

// UserJoin -
func (b *Chatbot) LeaveEvent(handler func(twitch.UserPartMessage)) {
	b.OnLeaveEvent = handler
}

// MentionEvent -
func (b *Chatbot) MentionEvent(handler func(twitch.PrivateMessage)) {
	b.OnMentionEvent = handler
}

// TriggerEvent - Событие триггера
func (b *Chatbot) TriggerEvent(handler func(twitch.PrivateMessage)) {
	b.OnTriggerEvent = handler
}

// MessagesEvent - Получаем все сообщения чата
func (b *Chatbot) MessagesEvent(handler func(twitch.PrivateMessage)) {
	b.OnMessagesEvent = handler
}

// UnknownCommand - Обрабатываем неизвестные команды
func (b *Chatbot) UnknownCommand(handler CommandHandler) {
	b.OnUnknownCommand = handler
}

// Checkers

// IsIgnoredUser - Проверяет, не в списке игнорируемых ли пользователь
func (b *Chatbot) IsIgnoredUser(username string) bool {
	return slices.ContainsFunc(b.Settings.IgnoredUsers, func(s string) bool {
		return strings.EqualFold(s, username)
	})
}

// IsMention - Проверяет, начинается ли сообщение с упоминания
func (b *Chatbot) IsMention(message string) bool {
	return strings.HasPrefix(message, fmt.Sprintf("@%s", b.Credentials.UserName))
}

// IsGlobalCommand - проверяет, является ли текст командой для указанного username
func (b *Chatbot) IsGlobalCommand(prefix, message string) bool {
	message = strings.TrimSpace(message)

	if !strings.HasPrefix(message, prefix) {
		return false
	}

	// Отрезаем префикс и берём первое слово как команду
	withoutPrefix := strings.TrimSpace(message[len(prefix):])
	parts := strings.Fields(withoutPrefix)

	if len(parts) == 0 {
		return false
	}

	return true
}

// IsTrigger - Проверяет, является ли сообщение триггером
func (b *Chatbot) IsTrigger(message string) bool {
	msg := strings.ToLower(message)
	for _, t := range b.Settings.Triggers {
		if strings.Contains(msg, t) {
			return true
		}
	}
	return false
}
