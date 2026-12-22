package threadview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

func TestThreadConversationViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source conversation.Conversation
		want   *threadview.ConversationView
	}{
		{"empty state", conversation.Conversation{}, nil},
		{"unbound", conversation.Conversation{State: conversation.Unbound}, nil},
		{
			"bound",
			conversation.Conversation{Provider: "claude", SessionID: "s1", State: "bound"},
			&threadview.ConversationView{Provider: "claude", SessionID: "s1", State: "bound"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, threadview.ConversationViewOf(tc.source))
		})
	}
}
