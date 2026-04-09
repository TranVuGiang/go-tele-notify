package telenotify

// ChatTarget represents a Telegram message destination.
// Use ChatID for numeric IDs (private chats, groups, supergroups, channels)
// or ChatUsername for public channels/groups by @username.
type ChatTarget struct {
	id       int64
	username string
}

// ChatID returns a ChatTarget for a numeric Telegram chat ID.
func ChatID(id int64) ChatTarget { return ChatTarget{id: id} }

// ChatUsername returns a ChatTarget for a public channel or group by @username.
func ChatUsername(username string) ChatTarget { return ChatTarget{username: username} }

func (c ChatTarget) isUsername() bool { return c.username != "" }
