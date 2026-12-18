package dialogue

import (
	"time"
)

type Prompt struct {
	RequestID  string    `json:"requestId"`
	Text       string    `json:"text"`
	State      string    `json:"state"`
	ProviderID string    `json:"providerId"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
