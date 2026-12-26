package dialogue

import (
	"time"
)

type Conversation struct {
	ChatID, ProviderID, SessionID string
	FirstSeenAt, LastActiveAt     time.Time
}
