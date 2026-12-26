package journal_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func TestEnvelope(t *testing.T) {
	empty := ""
	tests := []struct {
		name  string
		space *string
		want  string
	}{
		{
			name:  "space set",
			space: journal.SpaceUnlessEmpty("s1"),
			want:  `{"id":"i","name":"space.changed","target":"t","space":"s1","payload":{}}`,
		},
		{
			name:  "space omitted",
			space: journal.SpaceUnlessEmpty(""),
			want:  `{"id":"i","name":"space.changed","target":"t","payload":{}}`,
		},
		{
			name:  "space written as empty",
			space: &empty,
			want:  `{"id":"i","name":"space.changed","target":"t","space":"","payload":{}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := json.Marshal(journal.Envelope{
				ID:      "i",
				Name:    event.SpaceChanged,
				Target:  "t",
				Space:   tc.space,
				Payload: json.RawMessage(`{}`),
			})

			require.NoError(t, err)
			assert.Equal(t, tc.want, string(encoded))
		})
	}
}
