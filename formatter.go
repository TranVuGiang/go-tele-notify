package telenotify

import (
	"bytes"
	"fmt"
	"text/template"
	"time"
)

// MessageData is the data bag passed to a Formatter when building a message.
type MessageData struct {
	SenderLabel string
	Subject     string
	Body        string
	Timestamp   time.Time
	Extra       map[string]any
}

// Formatter is the extension point for controlling message text.
// Implementations must be safe for concurrent use.
type Formatter interface {
	Format(data MessageData) (string, error)
}

// FormatterFunc is a function adapter for Formatter.
type FormatterFunc func(data MessageData) (string, error)

func (f FormatterFunc) Format(data MessageData) (string, error) { return f(data) }

// DefaultFormatter returns plain text: "[SenderLabel] Subject\nBody".
// When SenderLabel is empty, the label prefix is omitted.
func DefaultFormatter() Formatter {
	return FormatterFunc(func(d MessageData) (string, error) {
		if d.SenderLabel != "" {
			return fmt.Sprintf("[%s] %s\n%s", d.SenderLabel, d.Subject, d.Body), nil
		}
		return fmt.Sprintf("%s\n%s", d.Subject, d.Body), nil
	})
}

// TemplateFormatter parses a Go text/template string and returns a Formatter.
// The template dot (.) is a MessageData value.
//
// Example (HTML parse mode):
//
//	`<b>[{{.SenderLabel}}]</b> {{.Subject}}
//	{{.Body}}
//	<i>{{.Timestamp.Format "2006-01-02 15:04:05 UTC"}}</i>`
func TemplateFormatter(tmplStr string) (Formatter, error) {
	t, err := template.New("msg").Parse(tmplStr)
	if err != nil {
		return nil, fmt.Errorf("telenotify: parse template: %w", err)
	}
	return FormatterFunc(func(d MessageData) (string, error) {
		var buf bytes.Buffer
		if err := t.Execute(&buf, d); err != nil {
			return "", fmt.Errorf("telenotify: execute template: %w", err)
		}
		return buf.String(), nil
	}), nil
}
