package dialogue

import (
	"time"
)

type Runner struct {
	ID, ChatID, ProviderID string
	StartedAt              time.Time
}
