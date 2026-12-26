package message_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
)

func TestReplyID(t *testing.T) {
	assert.Equal(t, "final-T1", message.ReplyID("T1"))
}

func TestRelated(t *testing.T) {
	cases := []struct {
		name    string
		a, b    string
		related bool
	}{
		{"the same text", "ONE", "ONE", true},
		{"a text and its extension", "ONE", "ONE TWO", true},
		{"an extension and its text", "ONE TWO", "ONE", true},
		{"diverging texts", "ONE", "TWO", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.related, message.Related(tc.a, tc.b))
		})
	}
}
