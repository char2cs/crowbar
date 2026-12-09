package prompt_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSendRejectsARequestThatIsNotWellFormed(t *testing.T) {
	cases := []struct {
		name      string
		text      string
		requestID string
	}{
		{"empty text", "", requestA},
		{"blank text", " \n\t", requestA},
		{"oversized text", strings.Repeat("a", 64*1024+1), requestA},
		{"a NUL byte", "a\x00b", requestA},
		{"a request id that is not a UUID", "hello", "not-a-uuid"},
		{"a missing request id", "hello", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, tc.requestID)

			require.ErrorIs(t, err, problem.ErrInvalidArgument)
			assert.Empty(t, w.term.writes)
			assert.Empty(t, w.spawner.inputs)
		})
	}
}

func TestSendAcceptsTheLargestTextAndNormalisesTheRequestID(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)

	_, err := w.prompt.Send(t.Context(), threadID, strings.Repeat("a", 64*1024), strings.ToUpper(requestA))

	require.NoError(t, err)
	assert.Equal(t, requestA, w.pending(t).RequestID)
}
