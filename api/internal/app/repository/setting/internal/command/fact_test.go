package command

import (
	"encoding/json"
	"testing"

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
	}{
		{"global", domainsetting.Value{Key: "git.a", Raw: "1"}},
		{"space scoped", domainsetting.Value{Key: "git.a", Space: "s1", Raw: "x"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw, err := encodeChanged(tc.value)

			require.NoError(t, err)
			var fact changedFact
			require.NoError(t, json.Unmarshal(raw, &fact))
			assert.NotEmpty(t, fact.ID)
			assert.Equal(t, event.SettingChanged, fact.Name)
			assert.Equal(t, tc.value.Key.String(), fact.Target)
			assert.Equal(t, tc.value.Space, fact.Space)
			var payload changedPayload
			require.NoError(t, json.Unmarshal(fact.Payload, &payload))
			assert.Equal(t, changedPayload{Key: tc.value.Key.String(), Space: tc.value.Space, Value: tc.value.Raw}, payload)
		})
	}
}
