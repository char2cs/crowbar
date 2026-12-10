package model

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type TerminalSessionView struct {
	ID        string    `json:"id"`
	Thread    string    `json:"threadId"`
	ProfileID string    `json:"profileId,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

func TerminalSessionViewOf(
	source domain.TerminalSession,
) TerminalSessionView {
	return TerminalSessionView{
		ID:        source.SessionID,
		Thread:    source.ChatID,
		ProfileID: source.ProfileID,
		Status:    source.State,
		CreatedAt: source.CreatedAt,
	}
}
