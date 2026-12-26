package chatbot

import (
	"fmt"

	"github.com/gempir/go-twitch-irc/v4"
	"github.com/go-redis/redis/v8"
	"github.com/nicklaw5/helix"
	openai "github.com/sashabaranov/go-openai"
	"github.com/yuriygr/go-chivandez/internal/utils"
)

// LoadInstance - Записывает в структуру инстанс бота
func (b *Chatbot) LoadInstance(instance string) (err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Собираем настройки
	b.Settings, err = b.repository.GetBotSettings(instance)
	if err != nil {
		return
	}

	// Собираем данные входа
	b.Credentials, err = b.repository.GetBotCredentials(instance)
	if err != nil {
		return
	}

	// Собираем платформу
	b.Platform, err = b.repository.GetBotPlatform(instance)
	if err != nil {
		return
	}

	// Собираем характер
	b.Character, err = b.repository.GetBotCharacter(instance)
	if err != nil {
		return
	}

	return
}

// LoadOpenAI - Создает клиента OpenAPI
func (b *Chatbot) LoadOpenAI() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.OpenAI == nil {
		conf := openai.DefaultConfig(b.Platform.Token)
		conf.AssistantVersion = "v1"
		conf.BaseURL = b.Platform.Path
		conf.APIType = openai.APITypeOpenAI

		b.OpenAI = openai.NewClientWithConfig(conf)
	}
}

// LoadShortMemory - Грузим памяти из редиса
func (b *Chatbot) LoadShortMemory(redis *redis.UniversalClient) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.ShortMemory == nil {
		key := fmt.Sprintf("memory:%s:%s", b.Credentials.UserName, b.Settings.Channel)
		b.ShortMemory = utils.NewChatMemory(redis, key, b.Settings.ContextSize)
	}
}

// LoadIRC -
func (b *Chatbot) LoadIRC() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.irc == nil {
		irc := twitch.NewClient(b.Credentials.UserName, fmt.Sprintf("oauth:%s", b.Credentials.AccessToken))
		irc.Join(b.Settings.Channel)
		irc.SetJoinRateLimiter(twitch.CreateDefaultRateLimiter())
		irc.Capabilities = append(irc.Capabilities, twitch.MembershipCapability)

		b.irc = irc
	}
}

// LoadHelix -
func (b *Chatbot) LoadHelix() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.helix == nil {
		helix, _ := helix.NewClient(&helix.Options{
			ClientID:       b.Credentials.ClientID,
			ClientSecret:   b.Credentials.ClientSecret,
			AppAccessToken: b.Credentials.AccessToken,
		})

		b.helix = helix
	}
}
