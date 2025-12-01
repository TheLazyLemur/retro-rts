package debug

import (
	"fmt"
	"time"
)

var Enabled = true

const maxMessages = 8

type Message struct {
	Text      string
	Timestamp time.Time
}

var messages []Message

func Log(format string, args ...any) {
	if !Enabled {
		return
	}

	msg := Message{
		Text:      fmt.Sprintf(format, args...),
		Timestamp: time.Now(),
	}

	messages = append(messages, msg)
	if len(messages) > maxMessages {
		messages = messages[1:]
	}

	// Also print to console
	fmt.Printf("[DEBUG] %s\n", msg.Text)
}

func GetMessages() []string {
	now := time.Now()
	result := make([]string, 0, len(messages))

	for _, m := range messages {
		// Fade out after 3 seconds
		if now.Sub(m.Timestamp) < 3*time.Second {
			result = append(result, m.Text)
		}
	}

	return result
}

func Clear() {
	messages = messages[:0]
}
