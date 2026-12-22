package model

import (
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

type ThreadConversationView struct {
	Provider  string `json:"providerId"`
	SessionID string `json:"sessionId"`
	State     string `json:"state"`
}

func ThreadConversationViewOf(
	source ledgerconversation.Conversation,
) *ThreadConversationView {
	if source.State == "" || source.State == ledgerconversation.Unbound {
		return nil
	}
	return &ThreadConversationView{
		Provider:  source.Provider,
		SessionID: source.SessionID,
		State:     string(source.State),
	}
}
