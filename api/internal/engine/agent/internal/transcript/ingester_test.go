package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestIngest_ForgettingAChatDropsWhatItHeldInMemory(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.EndsAtAction = true
	f.DispatchOn(t, model.ChannelHooks,
		canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1", Message: "go"},
		Delta(canonical.HookMessageDelta, "m1", "partial words"),
	)
	require.NotEmpty(t, f.Ingest.Snapshot(TestChat, f.State(t)))

	f.Ingest.ForgetChat(TestChat)

	assert.Empty(t, f.Ingest.Snapshot(TestChat, f.State(t)))
}

func TestIngest_AMarkIsAppendedToTheRunnersChat(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	marker := Row(t, modelledger.KindMarker, "", "", session.Marker{Kind: ledgermarker.DeadLetter, Detail: "x"})

	require.NoError(t, f.Ingest.Mark(t.Context(), f.Runner, marker))

	last := f.Rows()[len(f.Rows())-1]
	assert.Equal(t, modelledger.KindMarker, last.Kind)
}

func TestIngest_AMarkOfAChatGoneIsRefused(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	marker := Row(t, modelledger.KindMarker, "", "", session.Marker{Kind: ledgermarker.DeadLetter, Detail: "x"})
	f.Runner.CurrentChatID = ""

	err := f.Ingest.Mark(t.Context(), f.Runner, marker)

	require.Error(t, err)
}
