package telenotify

import (
	"context"
	"fmt"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// BotSender is the minimal interface needed from tgbotapi.BotAPI.
// Defined here to allow test substitution without a real Telegram connection.
type BotSender interface {
	Send(c tgbotapi.Chattable) (tgbotapi.Message, error)
	MakeRequest(endpoint string, params tgbotapi.Params) (*tgbotapi.APIResponse, error)
}

// Client sends Telegram notifications. Construct with New().
// All methods are safe for concurrent use after construction.
type Client struct {
	cfg       *Config
	bot       BotSender
	formatter Formatter
}

// Option is a functional option applied during New().
type Option func(*Client)

// WithFormatter replaces the default plain-text formatter.
func WithFormatter(f Formatter) Option {
	return func(c *Client) { c.formatter = f }
}

// WithBotSender injects a custom BotSender, intended for unit testing.
func WithBotSender(s BotSender) Option {
	return func(c *Client) { c.bot = s }
}

// New constructs a Client from cfg and optional Options.
// It validates the bot token by connecting to Telegram unless a custom
// BotSender is injected via WithBotSender.
func New(cfg *Config, opts ...Option) (*Client, error) {
	if cfg == nil {
		return nil, ErrNilConfig
	}

	c := &Client{
		cfg:       cfg,
		formatter: DefaultFormatter(),
	}

	for _, o := range opts {
		if o != nil {
			o(c)
		}
	}

	if c.bot == nil {
		bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
		if err != nil {
			return nil, fmt.Errorf("telenotify: create bot: %w", err)
		}
		c.bot = bot
	}

	return c, nil
}

// sendOpts holds per-call overrides.
type sendOpts struct {
	targets        []ChatTarget
	parseMode      string
	extra          map[string]any
	disablePreview bool
}

// SendOption is a per-call functional option for Send.
type SendOption func(*sendOpts)

// To overrides the default ChatIDs from Config for this specific message.
func To(targets ...ChatTarget) SendOption {
	return func(o *sendOpts) { o.targets = targets }
}

// WithParseMode overrides Config.DefaultParseMode for this message.
// Accepted values: "HTML", "MarkdownV2", "Markdown".
func WithParseMode(mode string) SendOption {
	return func(o *sendOpts) { o.parseMode = mode }
}

// WithExtra attaches arbitrary key-value data available in Formatter templates via .Extra.
func WithExtra(extra map[string]any) SendOption {
	return func(o *sendOpts) { o.extra = extra }
}

// WithDisablePreview disables web page link preview for this message only.
func WithDisablePreview() SendOption {
	return func(o *sendOpts) { o.disablePreview = true }
}

// Send formats and delivers a notification to all resolved targets.
// subject is the message title; body is the detail text.
// Returns ErrNoTargets when no targets are configured.
// Returns ErrPartialSend when at least one target fails (all targets are still attempted).
func (c *Client) Send(ctx context.Context, subject, body string, opts ...SendOption) error {
	so := &sendOpts{
		parseMode:      c.cfg.DefaultParseMode,
		disablePreview: c.cfg.DisableWebPagePreview,
	}
	for _, o := range opts {
		if o != nil {
			o(so)
		}
	}

	targets := so.targets
	if len(targets) == 0 {
		for _, id := range c.cfg.ChatIDs {
			targets = append(targets, ChatID(id))
		}
	}
	if len(targets) == 0 {
		return ErrNoTargets
	}

	data := MessageData{
		SenderLabel: c.cfg.SenderLabel,
		Subject:     subject,
		Body:        body,
		Timestamp:   time.Now().UTC(),
		Extra:       so.extra,
	}

	text, err := c.formatter.Format(data)
	if err != nil {
		return fmt.Errorf("telenotify: format message: %w", err)
	}

	var failed int
	for _, target := range targets {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := c.sendToTarget(target, text, so); err != nil {
			failed++
		}
	}

	if failed > 0 {
		return fmt.Errorf("telenotify: %d/%d targets failed: %w", failed, len(targets), ErrPartialSend)
	}
	return nil
}

func (c *Client) sendToTarget(target ChatTarget, text string, so *sendOpts) error {
	// Forum topic: tgbotapi v5.5.1 does not support MessageThreadID natively,
	// so we call MakeRequest directly with message_thread_id in params.
	if target.threadID != 0 {
		params := tgbotapi.Params{
			"chat_id":            strconv.FormatInt(target.id, 10),
			"text":               text,
			"parse_mode":         so.parseMode,
			"message_thread_id":  strconv.Itoa(target.threadID),
		}
		if so.disablePreview {
			params["disable_web_page_preview"] = "true"
		}
		if _, err := c.bot.MakeRequest("sendMessage", params); err != nil {
			return fmt.Errorf("telenotify: send to thread: %w", err)
		}
		return nil
	}

	var msg tgbotapi.MessageConfig
	if target.isUsername() {
		msg = tgbotapi.NewMessageToChannel(target.username, text)
	} else {
		msg = tgbotapi.NewMessage(target.id, text)
	}
	msg.ParseMode = so.parseMode
	msg.DisableWebPagePreview = so.disablePreview

	if _, err := c.bot.Send(msg); err != nil {
		return fmt.Errorf("telenotify: send to target: %w", err)
	}
	return nil
}
