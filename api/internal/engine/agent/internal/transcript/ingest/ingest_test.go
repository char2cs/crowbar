package ingest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestIngest_ForgettingAChatDropsWhatItHeldInMemory(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	f.Agent.EndsAtAction = true
	f.DispatchOn(t, model.ChannelHooks,
		model.CanonicalEvent{Kind: model.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		mapfix.Delta(model.HookMessageDelta, "m1", "partial words"),
	)
	require.NotEmpty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))

	f.Ingest.ForgetChat(draftfix.TestChat)

	assert.Empty(t, f.Ingest.Snapshot(draftfix.TestChat, f.State(t)))
}

func TestIngest_AMarkIsAppendedToTheRunnersChat(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	marker := mapfix.Row(t, ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})

	require.NoError(t, f.Ingest.Mark(t.Context(), f.Runner, marker))

	last := f.Rows()[len(f.Rows())-1]
	assert.Equal(t, ledger.KindMarker, last.Kind)
}

func TestIngest_AMarkOfAChatGoneIsRefused(
	t *testing.T,
) {
	f := ingestfix.NewIngestFixture(t)
	marker := mapfix.Row(t, ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerDeadLetter, Detail: "x"})
	f.Runner.CurrentChatID = ""

	err := f.Ingest.Mark(t.Context(), f.Runner, marker)

	require.Error(t, err)
}
