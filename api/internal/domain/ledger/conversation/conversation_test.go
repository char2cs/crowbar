package conversation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
)

func TestConversation_BindsSessionAndIsResumable(t *testing.T) {
	cases := []struct {
		name      string
		c         conversation.Conversation
		binds     bool
		resumable bool
	}{
		{"a bound session not yet turned", conversation.Conversation{SessionID: "s", State: conversation.Bound}, true, false},
		{"a bound session that turned", conversation.Conversation{SessionID: "s", State: conversation.Bound, Turned: true}, true, true},
		{"a lost session", conversation.Conversation{SessionID: "s", State: conversation.Lost, Turned: true}, false, false},
		{"another session", conversation.Conversation{SessionID: "t", State: conversation.Bound, Turned: true}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.binds, tc.c.BindsSession("s"))
			assert.Equal(t, tc.resumable, tc.c.Resumable())
		})
	}
}
