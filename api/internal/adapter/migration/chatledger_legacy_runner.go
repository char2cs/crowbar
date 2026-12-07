package migration

import (
	"time"
)

type ChatledgerLegacyRunner struct {
	ID, ChatID, ProviderID string
	StartedAt              time.Time
}
