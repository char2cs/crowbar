package command

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestEncodeChanged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value domainsetting.Value
		want  string
	}{
		{
			name:  "global",
			value: domainsetting.Value{Key: "git.a", Raw: "1"},
			want:  `{"id":"ID","name":"setting.changed","target":"git.a","payload":{"key":"git.a","value":"1"}}`,
		},
		{
			name:  "space scoped",
			value: domainsetting.Value{Key: "git.a", Space: "s1", Raw: "x"},
			want:  `{"id":"ID","name":"setting.changed","target":"git.a","space":"s1","payload":{"key":"git.a","space":"s1","value":"x"}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw, err := encodeChanged(tc.value)

			require.NoError(t, err)
			var fact journal.Envelope
			require.NoError(t, json.Unmarshal(raw, &fact))
			assert.NotEmpty(t, fact.ID)
			assert.Equal(t, tc.want, strings.Replace(string(raw), fact.ID, "ID", 1))
			assert.Equal(t, event.SettingChanged, fact.Name)
			assert.Equal(t, tc.value.Key.String(), fact.Target)
			assert.Equal(t, journal.SpaceUnlessEmpty(tc.value.Space), fact.Space)
			var payload changedPayload
			require.NoError(t, json.Unmarshal(fact.Payload, &payload))
			assert.Equal(t, changedPayload{Key: tc.value.Key.String(), Space: tc.value.Space, Value: tc.value.Raw}, payload)
		})
	}
}
