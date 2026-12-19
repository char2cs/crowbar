package legacychat

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
)

func Earliest(ts ...time.Time) (out time.Time) {
	for _, t := range ts {
		if t.IsZero() {
			continue
		}
		if out.IsZero() || t.Before(out) {
			out = t
		}
	}
	return out
}

func Latest(ts ...time.Time) (out time.Time) {
	for _, t := range ts {
		if t.After(out) {
			out = t
		}
	}
	return out
}

func UndatedConversation(c dialogue.Conversation) bool {
	return c.FirstSeenAt.IsZero() && c.LastActiveAt.IsZero()
}

func Oldest(chat Chat) time.Time {
	var ts []time.Time
	for _, c := range chat.Conversations {
		ts = append(ts, c.FirstSeenAt)
	}
	for _, t := range chat.Turns {
		ts = append(ts, t.StartedAt)
	}
	for _, p := range chat.Prompts {
		ts = append(ts, p.CreatedAt)
	}
	return Earliest(ts...)
}
