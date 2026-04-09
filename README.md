# Go Telegram Notifications

A lightweight Go library for sending Telegram notifications. Zero external dependencies beyond the official Telegram Bot API wrapper.

## Features

- Send messages to multiple chat IDs or `@username` channels in one call
- Customisable sender label per client instance
- Pluggable message formatter — built-in plain text, Go template, or bring your own
- Per-send overrides for target, parse mode, and link preview
- Environment-variable-based configuration via `caarlos0/env`
- `BotSender` interface for offline unit testing (no real Telegram required)
- Context-aware: respects cancellation between targets

## Installation

```bash
go get github.com/TranVuGiang/go-tele-notify
```

Requires **Go 1.22+**.

## Quick Start

```go
package main

import (
    "context"
    "log"

    telenotify "github.com/TranVuGiang/go-tele-notify"
)

func main() {
    cfg := &telenotify.Config{
        BotToken:         "YOUR_BOT_TOKEN",   // from @BotFather
        SenderLabel:      "my-service",
        DefaultParseMode: "HTML",
        ChatIDs:          []int64{-1001234567890},
    }

    client, err := telenotify.New(cfg)
    if err != nil {
        log.Fatal(err)
    }

    if err := client.Send(context.Background(), "Deployment done", "v1.2.3 is live"); err != nil {
        log.Println("notify:", err)
    }
}
```

## Configuration

### Option 1 — Struct literal

```go
cfg := &telenotify.Config{
    BotToken:              "7123456789:AAF...",
    SenderLabel:           "gaian-user",
    DefaultParseMode:      "HTML",          // "HTML" | "MarkdownV2" | "Markdown"
    DisableWebPagePreview: true,
    ChatIDs:               []int64{-1001111111111, -1002222222222},
}
```

### Option 2 — Environment variables

```go
cfg, err := telenotify.NewConfigFromEnv(nil)
```

| Variable | Required | Default | Description |
|---|---|---|---|
| `TELEGRAM_BOT_TOKEN` | yes | — | Bot token from @BotFather |
| `TELEGRAM_SENDER_LABEL` | no | `""` | Label prepended to every message |
| `TELEGRAM_PARSE_MODE` | no | `HTML` | `HTML`, `MarkdownV2`, or `Markdown` |
| `TELEGRAM_DISABLE_WEB_PREVIEW` | no | `false` | Suppress link previews globally |
| `TELEGRAM_CHAT_IDS` | no | `""` | Comma-separated list of default chat IDs |

Example `.env`:
```dotenv
TELEGRAM_BOT_TOKEN=7123456789:AAFxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TELEGRAM_SENDER_LABEL=gaian-user
TELEGRAM_PARSE_MODE=HTML
TELEGRAM_CHAT_IDS=-1001111111111,-1002222222222
```

#### Custom env prefix

```go
cfg, err := telenotify.NewConfigFromEnv(&env.Options{
    Prefix: "MYAPP_",
})
// reads MYAPP_TELEGRAM_BOT_TOKEN, MYAPP_TELEGRAM_CHAT_IDS, etc.
```

## Sending Messages

### Basic send

```go
err := client.Send(ctx, "subject", "body")
```

Uses the `ChatIDs` from `Config` as targets.

### Override targets per call

```go
err := client.Send(ctx, "Alert", "disk at 95%",
    telenotify.To(
        telenotify.ChatID(-1001234567890),       // numeric ID
        telenotify.ChatUsername("@ops_alerts"),  // public channel
    ),
)
```

### Override parse mode per call

```go
err := client.Send(ctx, "Deploy", "Done",
    telenotify.To(telenotify.ChatID(-1001234567890)),
    telenotify.WithParseMode("MarkdownV2"),
)
```

### Disable link preview for one message

```go
err := client.Send(ctx, "Link", "https://example.com",
    telenotify.To(telenotify.ChatID(-1001234567890)),
    telenotify.WithDisablePreview(),
)
```

### Pass extra data to the formatter

```go
err := client.Send(ctx, "KYC Result", "User was rejected",
    telenotify.To(telenotify.ChatID(-1001234567890)),
    telenotify.WithExtra(map[string]any{
        "userID":  "abc123",
        "reason":  "document_expired",
    }),
)
```

## Formatters

### Default formatter

No setup required. Produces:

```
[SenderLabel] Subject
Body
```

When `SenderLabel` is empty, the prefix is omitted.

### Go template formatter

```go
formatter, err := telenotify.TemplateFormatter(
    `<b>[{{.SenderLabel}}]</b> {{.Subject}}` + "\n" +
    `{{.Body}}` + "\n" +
    `<i>{{.Timestamp.Format "2006-01-02 15:04:05 UTC"}}</i>`,
)
if err != nil {
    log.Fatal(err)
}

client, err := telenotify.New(cfg, telenotify.WithFormatter(formatter))
```

The template dot `.` is a `MessageData` struct:

```go
type MessageData struct {
    SenderLabel string
    Subject     string
    Body        string
    Timestamp   time.Time     // UTC, set at Send() call time
    Extra       map[string]any
}
```

Accessing `Extra` in a template:

```
Version: {{index .Extra "version"}}
```

### Custom formatter

Implement the `Formatter` interface:

```go
type Formatter interface {
    Format(data MessageData) (string, error)
}
```

Or use `FormatterFunc` for a one-liner:

```go
client, err := telenotify.New(cfg,
    telenotify.WithFormatter(telenotify.FormatterFunc(func(d telenotify.MessageData) (string, error) {
        return fmt.Sprintf("🔔 %s\n%s", d.Subject, d.Body), nil
    })),
)
```

## Chat Targets

| Constructor | Use case |
|---|---|
| `telenotify.ChatID(-1001234567890)` | Private chat, group, supergroup, or channel by numeric ID |
| `telenotify.ChatUsername("@mychannel")` | Public channel or group by username |

To get a chat ID, forward a message from the target chat to [@userinfobot](https://t.me/userinfobot) or use the Telegram API's `getUpdates` method.

> **Note:** For private groups/channels the numeric ID is always negative.

## Error Handling

```go
import "errors"

err := client.Send(ctx, "subject", "body")

switch {
case err == nil:
    // success
case errors.Is(err, telenotify.ErrNoTargets):
    // no ChatIDs in config and no To(...) provided
case errors.Is(err, telenotify.ErrPartialSend):
    // at least one target failed; others may have succeeded
default:
    // formatter error, context cancellation, etc.
}
```

All targets are always attempted even when some fail. `ErrPartialSend` wraps the count:

```
telenotify: 1/3 targets failed: telenotify: one or more targets failed
```

## Testing

The `BotSender` interface allows injecting a mock without a real bot token:

```go
type mockSender struct {
    sent []tgbotapi.MessageConfig
}

func (m *mockSender) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
    if msg, ok := c.(tgbotapi.MessageConfig); ok {
        m.sent = append(m.sent, msg)
    }
    return tgbotapi.Message{}, nil
}

func TestMyHandler(t *testing.T) {
    mock := &mockSender{}
    cfg := &telenotify.Config{
        BotToken:         "fake",
        DefaultParseMode: "HTML",
    }
    client, _ := telenotify.New(cfg, telenotify.WithBotSender(mock))

    // inject client into your handler, then assert:
    if len(mock.sent) != 1 {
        t.Fatalf("expected 1 message, got %d", len(mock.sent))
    }
}
```

## Parse Mode Reference

| Mode | Notes |
|---|---|
| `HTML` | `<b>bold</b>`, `<i>italic</i>`, `<code>code</code>`, `<a href="...">link</a>` |
| `MarkdownV2` | Requires escaping special chars with `\`. More powerful but stricter. |
| `Markdown` | Legacy mode. Simpler but limited. Use `HTML` or `MarkdownV2` for new code. |

Full reference: [Telegram Bot API — Formatting options](https://core.telegram.org/bots/api#formatting-options)

## How to get a Bot Token

1. Open Telegram and search for **@BotFather**
2. Send `/newbot` and follow the prompts
3. Copy the token — it looks like `7123456789:AAFxxxxxxxx`
4. Add your bot to the target channel/group and promote it to **admin** with post permissions

## License

MIT
