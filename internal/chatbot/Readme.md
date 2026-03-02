```go
	myBot.AddCommand("помощь", func(cmd chatbot.Command, msg twitch.PrivateMessage) {
		reply := fmt.Sprintf("В чате %s умею выполнять следующие команды: %s", msg.Channel, myBot.GetCommands(", "))
		myBot.Reply(msg, reply)
	}, "чтоможешь")
```