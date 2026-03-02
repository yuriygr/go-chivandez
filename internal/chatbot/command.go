package chatbot

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gempir/go-twitch-irc/v4"
)

type TriggerHandler func(msg twitch.PrivateMessage)

type Command struct {
	Name string
	Args []string
}

type CommandHandler func(cmd Command, msg twitch.PrivateMessage)

func NewCommand(name string, args ...string) Command {
	return Command{
		Name: name,
		Args: args,
	}
}

// NewCommandFromMessage -
func NewCommandFromMessage(username string, text string) (Command, error) {
	if !IsCommand(username, text) {
		return Command{}, errors.New("this is not command")
	}

	txt := strings.TrimLeft(text, " ")

	// Проверяем базовые условия как в IsCommand
	if len(txt) < 2 || strings.Index(txt, username) != 0 {
		return Command{}, errors.New("unable to parse command call")
	}

	// Разбиваем на части, пропуская упоминание username
	parts := strings.FieldsFunc(txt[len(username):], unicode.IsSpace)

	// Должна быть хотя бы команда
	if len(parts) == 0 {
		return Command{}, errors.New("сommand not given")
	}

	// Извлекаем команду (первый непустой элемент после username)
	command := parts[0]
	attribute := []string{}

	// Проверяем, что команда начинается с буквы
	firstRune := rune(command[0])
	if !unicode.IsLetter(firstRune) {
		return Command{}, errors.New("сommand not valid")
	}

	// Извлекаем атрибут (если есть дополнительные части)
	if len(parts) > 1 {
		attribute = parts[1:]
	}

	return NewCommand(command, attribute...), nil
}

// NewGlobalCommandFromMessage - 
func NewGlobalCommandFromMessage(prefix, text string) (Command, error) {
	txt := strings.TrimSpace(text)

	if !strings.HasPrefix(txt, prefix) {
		return Command{}, errors.New("this is not a command")
	}

	withoutPrefix := strings.TrimSpace(txt[len(prefix):])
	if withoutPrefix == "" {
		return Command{}, errors.New("command not given")
	}

	parts := strings.Fields(withoutPrefix)
	if len(parts) == 0 {
		return Command{}, errors.New("command not given")
	}

	command := strings.ToLower(parts[0])

	firstRune, _ := utf8.DecodeRuneInString(command)
	if !unicode.IsLetter(firstRune) {
		return Command{}, errors.New("command not valid")
	}

	var args []string
	if len(parts) > 1 {
		args = parts[1:]
	}

	return NewCommand(command, args...), nil
}

// ArgsToString - Получает аргументы из строки
func (c Command) ArgsToString() string {
	return strings.Join(c.Args, " ")
}

// IsCommand - проверяет, является ли текст командой для указанного username
func IsCommand(username string, text string) bool {
	txt := strings.TrimLeft(text, " ")

	if len(txt) < 2 || strings.Index(txt, username) != 0 {
		return false
	}

	parts := strings.FieldsFunc(txt[1:], unicode.IsSpace)

	if len(parts) == 0 {
		return false
	}

	firstRune := rune(parts[0][0])
	return unicode.IsLetter(firstRune)
}

type Arg string

type CommandBuilder struct {
	names []string // Command names
}
