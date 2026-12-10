package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestThreadConversationViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source ledger.Conversation
		want   *model.ThreadConversationView
	}{
		{"empty state", ledger.Conversation{}, nil},
		{"unbound", ledger.Conversation{State: ledger.ConversationUnbound}, nil},
		{
			"bound",
			ledger.Conversation{Provider: "claude", SessionID: "s1", State: "bound"},
			&model.ThreadConversationView{Provider: "claude", SessionID: "s1", State: "bound"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ThreadConversationViewOf(tc.source))
		})
	}
}
