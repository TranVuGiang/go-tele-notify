package telenotify

import "github.com/caarlos0/env/v11"

// Config holds all static configuration for a Client.
// Fields can be populated from environment variables via NewConfigFromEnv.
type Config struct {
	// BotToken is the Telegram bot token issued by @BotFather.
	BotToken string `env:"TELEGRAM_BOT_TOKEN,required"`

	// SenderLabel is an optional label prepended to every message.
	SenderLabel string `env:"TELEGRAM_SENDER_LABEL" envDefault:""`

	// DefaultParseMode controls Telegram parse mode: "HTML" (default), "MarkdownV2", "Markdown".
	DefaultParseMode string `env:"TELEGRAM_PARSE_MODE" envDefault:"HTML"`

	// DisableWebPagePreview suppresses link previews globally when true.
	DisableWebPagePreview bool `env:"TELEGRAM_DISABLE_WEB_PREVIEW" envDefault:"false"`

	// ChatIDs is the default list of chat IDs used when Send is called without To(...).
	ChatIDs []int64 `env:"TELEGRAM_CHAT_IDS" envSeparator:","`
}

// NewConfigFromEnv parses Config from environment variables.
// Pass a non-nil *env.Options to customise prefix or tag lookup; pass nil for defaults.
func NewConfigFromEnv(opts *env.Options) (*Config, error) {
	cfg := new(Config)
	if opts != nil {
		if err := env.ParseWithOptions(cfg, *opts); err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
