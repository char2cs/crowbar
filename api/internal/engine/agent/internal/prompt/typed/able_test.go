package typed_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/internal/world"
)

func TestSendTypesDuringCompactionOnlyWhereTheProviderAcceptsIt(t *testing.T) {
	cases := []struct {
		name   string
		during []string
		check  func(*testing.T, *world.World, error)
	}{
		{"the provider accepts compaction", []string{"compaction"}, assertTyped},
		{"the provider accepts none", nil, assertRestarted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := world.New(t, "claude")
			w.IdleComposer(t)
			w.Agents.ByProvider["claude"].Presentation.PromptSubmit.Type.AcceptsDuring = tc.during
			w.Append(t, ledger.KindMarker, "", session.Marker{Kind: session.MarkerCompactionStarted})

			_, err := w.Prompt.Send(t.Context(), world.ThreadID, "hello", world.RequestA)

			tc.check(t, w, err)
		})
	}
}

func assertRestarted(
	t *testing.T,
	w *world.World,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Empty(t, w.Term.Writes)
	assert.Equal(t, prompt.DeliveryRestart, w.Pending(t).Delivery)
}
