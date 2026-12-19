package chat_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

func TestChatType_ClosedTaxonomy(t *testing.T) {
	want := []chat.Type{
		chat.TypeChat,
		chat.TypeWorkflow,
	}
	for _, tc := range want {
		if tc == "" {
			t.Fatalf("chat type constant is empty")
		}
	}
}
