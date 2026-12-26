package chatbot

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gempir/go-twitch-irc/v4"
	"github.com/nicklaw5/helix"
	openai "github.com/sashabaranov/go-openai"
	"github.com/yuriygr/go-chivandez/internal/infrastructure"
	"github.com/yuriygr/go-chivandez/internal/models"
	"github.com/yuriygr/go-chivandez/internal/repository"
	"github.com/yuriygr/go-chivandez/internal/utils"
	"go.uber.org/zap"
)

type Chatbot struct {
	mu sync.RWMutex

	SystemPrompt string

	// Settings from Database
	Settings    models.BotSettings
	Credentials models.BotCredentials
	Platform    models.Platform
	Character   models.BotCharacter

	Admin string

	// Clients
	irc    *twitch.Client
	helix  *helix.Client
	OpenAI *openai.Client

	// Память бота
	ShortMemory *utils.ChatMemory

	// Очередь генерации — обрабатывает меншены и триггеры строго последовательно
	Queue *GenerateQueue

	//
	repository *repository.Repository
	logger     *zap.Logger

	// Handlers for triggers and commands
	globalCommandHandlers map[string]CommandHandler
	commandHandlers       map[string]CommandHandler

	// Lifetime handlers
	OnStarted   func()
	OnConnected func()
	OnStopped   func(os.Signal)

	// Хендлеры событий чата
	OnMessagesEvent func(twitch.PrivateMessage)
	OnJoinEvent     func(twitch.UserJoinMessage)
	OnLeaveEvent    func(twitch.UserPartMessage)
	OnMentionEvent  func(twitch.PrivateMessage)
	OnTriggerEvent  func(twitch.PrivateMessage)

	OnUnknownCommand CommandHandler

	// Каналы
	stopChan chan os.Signal
}

func NewChatbot(instance string, infr *infrastructure.Container, repository *repository.Repository) *Chatbot {

	bot := Chatbot{
		SystemPrompt: infr.Config.SystemPrompt,

		repository: repository,
		logger:     infr.Logger,

		Admin: "yuriygr",

		Queue: NewGenerateQueue(),

		// Методы команд
		globalCommandHandlers: make(map[string]CommandHandler, 0),
		commandHandlers:       make(map[string]CommandHandler, 0),

		// Методы
		OnStarted:   func() {},
		OnConnected: func() {},
		OnStopped:   func(os.Signal) {},

		OnMessagesEvent: func(twitch.PrivateMessage) {},
		OnJoinEvent:     func(twitch.UserJoinMessage) {},
		OnLeaveEvent:    func(twitch.UserPartMessage) {},
		OnMentionEvent:  func(twitch.PrivateMessage) {},
		OnTriggerEvent:  func(twitch.PrivateMessage) {},

		OnUnknownCommand: func(Command, twitch.PrivateMessage) {},
	}

	// Получаем бота из инстанса
	bot.LoadInstance(instance)

	// Загружаем блаблабла
	bot.LoadOpenAI()
	bot.LoadShortMemory(&infr.Redis)
	bot.LoadIRC()
	bot.LoadHelix()

	bot.irc.OnPrivateMessage(func(msg twitch.PrivateMessage) {
		// Отсекаем все то что не нужно нам
		if bot.Settings.Channel != msg.Channel {
			return
		}

		// Для отслеживания каждого сообщения
		bot.OnMessagesEvent(msg)

		// Игнорируем команды от пользователя
		if bot.IsIgnoredUser(msg.User.Name) {
			return
		}

		// Команды и обращениек боту
		if bot.IsMention(msg.Message) {
			// Форматируем сообщение в команду
			cmd, err := NewCommandFromMessage(fmt.Sprintf("@%s", bot.Credentials.UserName), msg.Message)
			if err == nil {
				// Исполняем команду если она есть
				if cmdHandler, ok := bot.commandHandlers[cmd.Name]; ok {
					go cmdHandler(cmd, msg)
					return
				} else {
					// И обрабатываем если она нам неизвестна
					go bot.OnUnknownCommand(cmd, msg)
				}
			}

			// Если включены меншены
			if bot.Settings.EnabledMentions {
				go bot.OnMentionEvent(msg)
			}

			return
		}
		// Команда триггера
		if bot.IsTrigger(msg.Message) && bot.Settings.EnabledTriggers {
			go bot.OnTriggerEvent(msg)
			return
		}

		// Проверяем глобальная ли команда
		if bot.IsGlobalCommand("!", msg.Message) && (msg.User.Name == bot.Admin) {
			// Форматируем сообщение в команду
			cmd, err := NewGlobalCommandFromMessage("!", msg.Message)
			if err == nil {
				// Исполняем команду если она есть
				if cmdHandler, ok := bot.globalCommandHandlers[cmd.Name]; ok {
					go cmdHandler(cmd, msg)
					return
				}
			}
			return
		}
	})

	bot.irc.OnSelfJoinMessage(func(message twitch.UserJoinMessage) {
		bot.logger.Info("self joined", zap.Any("message", message.Raw))
	})

	bot.irc.OnUserJoinMessage(bot.OnJoinEvent)

	bot.irc.OnUserPartMessage(bot.OnLeaveEvent)

	return &bot
}

// HELIX штуки

// RequestAppAccessToken -
func (b *Chatbot) RequestAppAccessToken() error {
	resp, err := b.helix.RequestAppAccessToken([]string{"user:read:email"})
	if err != nil {
		return err
	}
	b.helix.SetAppAccessToken(resp.Data.AccessToken)

	return nil
}

// GetStream -
func (b *Chatbot) GetStream(channel string) []helix.Stream {
	b.RequestAppAccessToken()

	response, err := b.helix.GetStreams(&helix.StreamsParams{
		UserLogins: []string{channel},
	})
	if err != nil {
		b.logger.Warn("failed to get stream info", zap.Error(err))
	}

	return response.Data.Streams
}

// Reply - Обертка над IRC функциями Reply, но с добавлением запоминания что сказал
func (b *Chatbot) Reply(ctx context.Context, msg twitch.PrivateMessage, text string) {
	b.logger.Debug("reply", zap.String("channel", msg.Channel), zap.String("text", text))

	b.RememberWhatUserSay(ctx, models.ChatMessage{
		Username: b.Credentials.UserName,
		Message:  text,
		Role:     openai.ChatMessageRoleAssistant,
		Time:     time.Now().UTC().Format(time.RFC3339),
	})

	b.irc.Reply(msg.Channel, msg.ID, text)
}

// Say - Обертка над IRC функциями Say, но с добавлением запоминания что сказал
func (b *Chatbot) Say(ctx context.Context, msg twitch.PrivateMessage, text string) {
	b.logger.Debug("say", zap.String("channel", msg.Channel), zap.String("text", text))

	b.RememberWhatUserSay(ctx, models.ChatMessage{
		Username: b.Credentials.UserName,
		Message:  text,
		Role:     openai.ChatMessageRoleAssistant,
		Time:     time.Now().UTC().Format(time.RFC3339),
	})

	b.irc.Say(msg.Channel, text)
}

// Start - Запускает бота
// TODO: Использовать ctx
func (b *Chatbot) Start(ctx context.Context) {
	b.OnStarted()

	b.stopChan = make(chan os.Signal, 1)
	signal.Notify(b.stopChan, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		b.irc.OnConnect(func() {
			b.OnConnected()
		})
		b.irc.Connect()
		defer b.irc.Disconnect()
	}()
	sig := <-b.stopChan

	b.OnStopped(sig)
}

func (b *Chatbot) Stop() {
	if b.stopChan == nil {
		return
	}
	select {
	case b.stopChan <- syscall.SIGINT:
	default:
	}
}

func (b *Chatbot) Depart(channel string) {
	b.irc.Depart(channel)
}
