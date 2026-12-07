package migration

import (
	"time"
)

type ChatledgerLegacyPrompt struct {
	RequestID  string    `json:"requestId"`
	Text       string    `json:"text"`
	State      string    `json:"state"`
	ProviderID string    `json:"providerId"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
