package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

type ConversationView struct {
	Provider  string `json:"providerId"`
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
}

func ConversationViewOf(
	source conversation.Conversation,
) *ConversationView {
	if source.State == "" || source.State == conversation.Unbound {
		return nil
	}
	return &ConversationView{
		Provider:  source.Provider,
		SessionID: source.SessionID,
		State:     string(source.State),
	}
}
