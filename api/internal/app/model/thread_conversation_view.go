package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type ThreadConversationView struct {
	Provider  string `json:"providerId"`
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
}

func ThreadConversationViewOf(
	source ledger.Conversation,
) *ThreadConversationView {
	if source.State == "" || source.State == ledger.ConversationUnbound {
		return nil
	}
	return &ThreadConversationView{
		Provider:  source.Provider,
		SessionID: source.SessionID,
		State:     string(source.State),
	}
}
