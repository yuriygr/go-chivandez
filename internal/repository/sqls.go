package repository

// Все что касается первоначального запуска
const (
	selectBotSettings = `
		select bs.* from bot_settings as bs where bs.uuid = ? limit 1
	`

	selectBotCredentials = `
		select
			bc.*
		from bot_credentials as bc
		left join bot_settings as bs on bs.account = bc.username
		where bs.uuid = ? limit 1
	`

	selectBotPlatform = `
		select
			p.*
		from ai_platforms as p
		left join bot_settings as bs on bs.platform = p.code
		where bs.uuid = ? limit 1
	`

	selectBotCharacter = `
		select
			c.*
		from bot_character as c
		left join bot_settings as bs on bs.uuid = c.bot_uuid
		where bs.uuid = ? limit 1
	`
)

// Измненения настроек
const (
	changeBotCharacter = `
		update
			bot_character
		SET
			prompt = :r.prompt,
			temperature = :r.temperature,
			top_p = :r.top_p
		where
			bot_uuid = :r.bot_uuid
	`
)
