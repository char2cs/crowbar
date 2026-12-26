package prompt_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

func TestPromptSend_OfAnUnknownThreadFails(t *testing.T) {
	_, err := newPrompt(nil).Send(t.Context(), "gone", "hello", requestID)

	require.ErrorIs(t, err, record.ErrDeleted)
}

func TestPromptSend_RejectsARequestThatIsNotWellFormed(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		requestID string
	}{
		{"empty text", "", requestID},
		{"blank text", " \n\t", requestID},
		{"oversized text", strings.Repeat("a", 64*1024+1), requestID},
		{"a NUL byte", "a\x00b", requestID},
		{"a request id that is not a UUID", "hello", "not-a-uuid"},
		{"a missing request id", "hello", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := newPrompt(map[string]record.Record{threadID: {ID: threadID}}).Send(t.Context(), threadID, tc.text, tc.requestID)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
		})
	}
}
