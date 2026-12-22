package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	ledgerconversation "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

func TestThreadConversationViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source ledgerconversation.Conversation
		want   *model.ThreadConversationView
	}{
		{"empty state", ledgerconversation.Conversation{}, nil},
		{"unbound", ledgerconversation.Conversation{State: ledgerconversation.Unbound}, nil},
		{
			"bound",
			ledgerconversation.Conversation{Provider: "claude", SessionID: "s1", State: "bound"},
			&model.ThreadConversationView{Provider: "claude", SessionID: "s1", State: "bound"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ThreadConversationViewOf(tc.source))
		})
	}
}
