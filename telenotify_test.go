package telenotify_test

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	telenotify "github.com/TranVuGiang/go-tele-notify"
)

// mockSender records the last message sent and optionally returns an error.
type mockSender struct {
	sent    []tgbotapi.MessageConfig
	params  []tgbotapi.Params
	err     error
}

func (m *mockSender) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	if msg, ok := c.(tgbotapi.MessageConfig); ok {
		m.sent = append(m.sent, msg)
	}
	return tgbotapi.Message{}, m.err
}

func (m *mockSender) MakeRequest(_ string, params tgbotapi.Params) (*tgbotapi.APIResponse, error) {
	m.params = append(m.params, params)
	return &tgbotapi.APIResponse{Ok: true}, m.err
}

func newTestClient(t *testing.T, mock *mockSender, opts ...telenotify.Option) *telenotify.Client {
	t.Helper()
	cfg := &telenotify.Config{
		BotToken:         "fake-token",
		SenderLabel:      "TestBot",
		DefaultParseMode: "HTML",
	}
	allOpts := append([]telenotify.Option{telenotify.WithBotSender(mock)}, opts...)
	c, err := telenotify.New(cfg, allOpts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestSend_DefaultFormatter(t *testing.T) {
	mock := &mockSender{}
	c := newTestClient(t, mock)

	err := c.Send(context.Background(), "Hello", "World",
		telenotify.To(telenotify.ChatID(12345)),
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if len(mock.sent) != 1 {
		t.Fatalf("expected 1 message sent, got %d", len(mock.sent))
	}
	want := "[TestBot] Hello\nWorld"
	if got := mock.sent[0].Text; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestSend_TemplateFormatter(t *testing.T) {
	mock := &mockSender{}
	f, err := telenotify.TemplateFormatter("<b>{{.SenderLabel}}</b>: {{.Subject}}\n{{.Body}}")
	if err != nil {
		t.Fatal(err)
	}
	c := newTestClient(t, mock, telenotify.WithFormatter(f))

	err = c.Send(context.Background(), "Alert", "disk full",
		telenotify.To(telenotify.ChatID(99)),
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	want := "<b>TestBot</b>: Alert\ndisk full"
	if got := mock.sent[0].Text; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestSend_MultipleTargets(t *testing.T) {
	mock := &mockSender{}
	c := newTestClient(t, mock)

	err := c.Send(context.Background(), "Broadcast", "msg",
		telenotify.To(telenotify.ChatID(1), telenotify.ChatID(2), telenotify.ChatUsername("@mychan")),
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if len(mock.sent) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(mock.sent))
	}
}

func TestSend_NoTargets(t *testing.T) {
	mock := &mockSender{}
	c := newTestClient(t, mock)

	err := c.Send(context.Background(), "Hello", "World")
	if !errors.Is(err, telenotify.ErrNoTargets) {
		t.Errorf("expected ErrNoTargets, got %v", err)
	}
}

func TestSend_PartialFailure(t *testing.T) {
	mock := &mockSender{err: errors.New("telegram error")}
	c := newTestClient(t, mock)

	err := c.Send(context.Background(), "Hello", "World",
		telenotify.To(telenotify.ChatID(1), telenotify.ChatID(2)),
	)
	if !errors.Is(err, telenotify.ErrPartialSend) {
		t.Errorf("expected ErrPartialSend, got %v", err)
	}
}

func TestSend_DefaultChatIDsFromConfig(t *testing.T) {
	mock := &mockSender{}
	cfg := &telenotify.Config{
		BotToken:         "fake",
		DefaultParseMode: "HTML",
		ChatIDs:          []int64{111, 222},
	}
	c, err := telenotify.New(cfg, telenotify.WithBotSender(mock))
	if err != nil {
		t.Fatal(err)
	}

	if err := c.Send(context.Background(), "s", "b"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if len(mock.sent) != 2 {
		t.Fatalf("expected 2 messages from config ChatIDs, got %d", len(mock.sent))
	}
}

func TestSend_ContextCancelled(t *testing.T) {
	mock := &mockSender{}
	c := newTestClient(t, mock)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := c.Send(ctx, "s", "b",
		telenotify.To(telenotify.ChatID(1)),
	)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestNew_NilConfig(t *testing.T) {
	_, err := telenotify.New(nil)
	if !errors.Is(err, telenotify.ErrNilConfig) {
		t.Errorf("expected ErrNilConfig, got %v", err)
	}
}
