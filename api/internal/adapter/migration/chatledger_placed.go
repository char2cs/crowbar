package migration

import (
	"time"
)

type chatledgerPlaced struct {
	ChatID, ProviderID string
	At                 time.Time
}
