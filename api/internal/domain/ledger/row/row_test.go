package row_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestDecodeBody_RoundTripsWhatNewRowEncoded(t *testing.T) {
	entry, err := row.NewRow(row.KindPromptSettled, "", "",
		prompt.Settled{RequestID: "r1", Consumed: true, Reason: prompt.ReasonProviderBuiltin})
	require.NoError(t, err)

	got, err := row.DecodeBody[prompt.Settled](entry)
	require.NoError(t, err)
	assert.Equal(t, prompt.Settled{RequestID: "r1", Consumed: true, Reason: "provider_builtin"}, got)

	_, err = row.DecodeBody[prompt.Settled](row.Row{Body: json.RawMessage("[")})
	assert.Error(t, err)
}

func TestNewRow_RefusesABodyThatCannotBeEncoded(t *testing.T) {
	_, err := row.NewRow(row.KindUserMessage, "T1", "", make(chan int))
	assert.Error(t, err)
}

func TestScopedKeyRoundTrips(t *testing.T) {
	cases := []struct {
		name, scope, id string
	}{
		{"main scope", "", "tool-1"},
		{"subagent scope", "agent-1", "tool-1"},
		{"empty id", "agent-1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			scope, id := row.SplitScopedKey(row.ScopedKey(c.scope, c.id))
			assert.Equal(t, c.scope, scope)
			assert.Equal(t, c.id, id)
		})
	}
}

func TestScopedKeyDistinguishesScopes(t *testing.T) {
	assert.NotEqual(t, row.ScopedKey("a", "b"), row.ScopedKey("", "ab"))
}
