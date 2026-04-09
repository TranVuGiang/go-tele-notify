package telenotify_test

import (
	"context"
	"fmt"

	telenotify "github.com/Gaian-Network/go-tele-notify"
)

func ExampleClient_Send_default() {
	cfg := &telenotify.Config{
		BotToken:         "YOUR_BOT_TOKEN",
		SenderLabel:      "gaian-user",
		DefaultParseMode: "HTML",
		ChatIDs:          []int64{-1001234567890},
	}

	client, err := telenotify.New(cfg)
	if err != nil {
		panic(err)
	}

	if err := client.Send(context.Background(), "KYC Failed", "User abc123 was rejected"); err != nil {
		fmt.Println("error:", err)
	}
}

func ExampleClient_Send_template() {
	cfg := &telenotify.Config{
		BotToken:         "YOUR_BOT_TOKEN",
		SenderLabel:      "gaian-user",
		DefaultParseMode: "HTML",
	}

	formatter, err := telenotify.TemplateFormatter(
		`<b>[{{.SenderLabel}}]</b> {{.Subject}}` + "\n" +
			`{{.Body}}` + "\n" +
			`<i>{{.Timestamp.Format "2006-01-02 15:04:05 UTC"}}</i>`,
	)
	if err != nil {
		panic(err)
	}

	client, err := telenotify.New(cfg, telenotify.WithFormatter(formatter))
	if err != nil {
		panic(err)
	}

	err = client.Send(
		context.Background(),
		"Deployment Complete",
		"Service v1.2.3 is live",
		telenotify.To(telenotify.ChatID(-1001234567890), telenotify.ChatUsername("@my_alerts")),
		telenotify.WithExtra(map[string]any{"version": "v1.2.3"}),
	)
	if err != nil {
		fmt.Println("error:", err)
	}
}

func ExampleNewConfigFromEnv() {
	// Reads TELEGRAM_BOT_TOKEN, TELEGRAM_SENDER_LABEL, TELEGRAM_CHAT_IDS, etc.
	cfg, err := telenotify.NewConfigFromEnv(nil)
	if err != nil {
		panic(err)
	}

	client, err := telenotify.New(cfg)
	if err != nil {
		panic(err)
	}

	_ = client.Send(context.Background(), "Hello", "World")
}
