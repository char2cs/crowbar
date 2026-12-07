package model

import "time"

type ChatConversation struct {
	ChatID       string    `json:"chatId"`
	ProviderID   string    `json:"providerId"`
	SessionID    string    `json:"sessionId"`
	FirstSeenAt  time.Time `json:"firstSeenAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
}
