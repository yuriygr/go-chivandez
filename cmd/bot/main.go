//go:build bot

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/gempir/go-twitch-irc/v4"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/joho/godotenv/autoload"
	"github.com/sashabaranov/go-openai"
	"github.com/yuriygr/go-chivandez/internal/chatbot"
	"github.com/yuriygr/go-chivandez/internal/infrastructure"
	"github.com/yuriygr/go-chivandez/internal/repository"
)

func registerEvents(myBot *chatbot.Chatbot) {
	// Отслеживаем каждое сообщение
	myBot.MessagesEvent(func(msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		// Запоминаем что говорит пользователь
		myBot.RememberWhatUserSay(ctx, msg.User.Name, msg.Message, openai.ChatMessageRoleUser)
	})

	// Когда человек упоминает бота
	myBot.MentionEvent(func(msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		messages, err := myBot.ShortMemory.GetAll(ctx)
		if err != nil {
			fmt.Println(err)
		}

		response, err := myBot.GenerateMessage(ctx, messages)
		if err != nil {
			myBot.Reply(ctx, msg, err.Error())
			return
		}

		if response == "" {
			myBot.Reply(ctx, msg, "Ничего в голову не приходит, сорян Starege")
			return
		}

		if utf8.RuneCountInString(response) > 345 {
			myBot.Reply(ctx, msg, fmt.Sprintf("Я много что могу сказать (примерно %d символов), но Твитч против, давай еще раз спроси меня об этой херне", utf8.RuneCountInString(response)))
			return
		}

		myBot.Reply(ctx, msg, response)
	})

	// Триггеры
	myBot.TriggerEvent(func(msg twitch.PrivateMessage) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		messages, err := myBot.ShortMemory.GetAll(ctx)
		if err != nil {
			fmt.Println(err)
		}

		response, err := myBot.GenerateMessage(ctx, messages)
		if err != nil {
			myBot.Reply(ctx, msg, err.Error())
			return
		}

		if response == "" {
			return
		}

		if utf8.RuneCountInString(response) > 345 {
			return
		}

		myBot.Reply(ctx, msg, response)
	})
}

func registerCommands(myBot *chatbot.Chatbot) {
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

		myBot.Reply(ctx, msg, fmt.Sprintf("Кол-во сообщений в контексте: %d", myBot.ShortMemorySize(ctx)))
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
		return
	}
	defer infr.Close()

	repository := repository.NewRepository(infr.Storage)

	// Собираем Чатбота
	myBot := chatbot.NewChatbot(os.Getenv("instance"), infr, repository)

	registerEvents(myBot)
	registerCommands(myBot)

	go myBot.Start(ctx)

	// Ждём сигнала завершения
	<-ctx.Done()

	// Graceful shutdown
	log.Println("Shutting down...")
	//myBot.GracefulShutdown(15 * time.Second)

	log.Println("Bot stopped")
}
