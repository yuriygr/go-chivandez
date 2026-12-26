package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gempir/go-twitch-irc/v4"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/joho/godotenv/autoload"
	"github.com/sashabaranov/go-openai"
	"github.com/yuriygr/go-chivandez/internal/chatbot"
	"github.com/yuriygr/go-chivandez/internal/infrastructure"
	"github.com/yuriygr/go-chivandez/internal/models"
	"github.com/yuriygr/go-chivandez/internal/repository"
)

func registerEvents(myBot *chatbot.Chatbot) {
	// Все сообщения пишем в память как есть, включая триггеры и меншены —
	// хронология не трогается, модель видит чат целиком
	myBot.MessagesEvent(func(msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		myBot.RememberWhatUserSay(ctx, models.ChatMessage{
			Username: msg.User.Name,
			Message:  msg.Message,
			Role:     openai.ChatMessageRoleUser,
			Time:     time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Меншены и триггеры идут в одну очередь.
	// Триггерное сообщение сохраняется в запросе и передаётся в GenerateMessage отдельно —
	// актуальная история берётся прямо перед генерацией уже внутри воркера.
	enqueue := func(msg twitch.PrivateMessage) {
		myBot.Queue.Push(chatbot.GenerateRequest{
			Trigger: models.ChatMessage{
				Username: msg.User.Name,
				Message:  msg.Message,
				Role:     openai.ChatMessageRoleUser,
				Time:     time.Now().UTC().Format(time.RFC3339),
			},
			Msg: msg,
		})
	}

	myBot.MentionEvent(enqueue)
	myBot.TriggerEvent(func(msg twitch.PrivateMessage) {
		if rand.Float64() < myBot.Settings.TriggerChance {
			enqueue(msg)
		}
	})
}

func registerCommands(myBot *chatbot.Chatbot) {
	// Список доступных команд
	myBot.AddCommand([]string{"команды"}, func(cmd chatbot.Command, msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		if (msg.User.Name == myBot.Admin) || chatbot.IsModerator(msg.User) {
			myBot.Reply(ctx, msg, myBot.GetCommands(", "))
			return
		}
	})

	// Команда контекста
	myBot.AddCommand([]string{"контекст"}, func(cmd chatbot.Command, msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		if (msg.User.Name == myBot.Admin) || chatbot.IsModerator(msg.User) {
			switch cmd.ArgsToString() {
			case "сброс":
				if myBot.ClearShortMemory(ctx) {
					myBot.Reply(ctx, msg, "Понял, прощайте, чаттерсы imNOTcrying")
					return
				}
			}
		}

		// Для остальных
		myBot.Reply(ctx, msg, fmt.Sprintf("Кол-во сообщений в контексте: %d", myBot.ShortMemorySize(ctx)))
	})

	// Возвращает UUID инстанса
	myBot.AddCommand([]string{"инстанс"}, func(cmd chatbot.Command, msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		if (msg.User.Name == myBot.Admin) || chatbot.IsModerator(msg.User) {
			myBot.Reply(ctx, msg, myBot.Settings.UUID)
			return
		}
	})

	// Команда переклички
	myBot.AddGlobalCommand([]string{"перекличка"}, func(cmd chatbot.Command, msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()

		myBot.Reply(ctx, msg, "Я не бот")
	})
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Начинка
	infr, err := infrastructure.NewContainer()
	if err != nil {
		panic(err)
	}
	defer infr.Close()
	repository := repository.NewRepository(infr.Storage)

	// Собираем Чатбота
	myBot := chatbot.NewChatbot(os.Getenv("instance"), infr, repository)

	registerEvents(myBot)
	registerCommands(myBot)

	// Запускаем воркер очереди генерации
	go myBot.StartQueue(ctx)

	// Запускаем Чатбота
	go myBot.Start(ctx)

	// Ждём сигнала завершения
	<-ctx.Done()

	// Graceful shutdown
	log.Println("Shutting down...")

	log.Println("Bot stopped")
}
