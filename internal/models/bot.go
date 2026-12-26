package models

type BotCredentials struct {
	UserName     string `db:"bc.username"`
	AccessToken  string `db:"bc.access_token"`
	RefreshToken string `db:"bc.refresh_token"`
	ClientID     string `db:"bc.client_id"`
	ClientSecret string `db:"bc.client_secret"`
}

type BotSettings struct {
	UUID    string `db:"bs.uuid"`
	Channel string `db:"bs.channel"`

	ContextSize   int       `db:"bs.context_size"`
	IgnoredUsers  JsonSlice `db:"bs.ignored_users"`
	Triggers      JsonSlice `db:"bs.triggers"`
	TriggerChance float64   `db:"bs.trigger_chance"`

	IsActive        bool `db:"bs.is_active"`
	EnabledMentions bool `db:"bs.enabled_mentions"`
	EnabledTriggers bool `db:"bs.enabled_triggers"`
}

type BotCharacter struct {
	BotUUID          string  `db:"c.bot_uuid"`
	Prompt           string  `db:"c.prompt"`
	Temperature      float32 `db:"c.temperature"`
	TopP             float32 `db:"c.top_p"`
	FrequencyPenalty float32 `db:"c.frequency_penalty"`
	PresencePenalty  float32 `db:"c.presence_penalty"`
	MaxTokens        int     `db:"c.max_tokens"`
}

// ChatMessage представляет сообщение в чате
type ChatMessage struct {
	Username string `json:"username"` // Имя пользователя
	Message  string `json:"message"`  // Текст сообщения
	Role     string `json:"role"`     // Роль пользователя
	Time     string `json:"time"`     // Время в формате ISO 8601
}

// SystemPromptProps -
type SystemPromptProps struct {
	StreamerUsername string
	StreamStatus     string
	StreamGame       string

	BotUsername     string
	CharacterPrompt string
	MaxLength       int
	Now             string
	ReplyTo         string
}
