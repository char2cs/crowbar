package migration

import (
	"time"
)

type ChatledgerLegacyConversation struct {
	ChatID, ProviderID, SessionID string
	FirstSeenAt, LastActiveAt     time.Time
}
