package agent_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func TestStages_AttachmentsLiveUnderThePathsPortDirectory(t *testing.T) {
	w := newWorld(t)

	stored, err := agent.StagesOf(w.agent).Attachments.Upload("t1", "u1", "note.txt", []byte("hello"))

	require.NoError(t, err)
	data, _, err := agent.StagesOf(w.agent).Attachments.Get("t1", stored.FileName)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))
	assert.DirExists(t, filepath.Join(w.home, "attachments", "t1"))
}

func TestStages_ChoicesListTheEmbeddedProvidersThePreferencesAllow(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	listed, err := stages.Choices.List(t.Context())
	require.NoError(t, err)
	ids := make([]string, 0, len(listed))
	for _, p := range listed {
		ids = append(ids, p.ID)
		assert.True(t, p.Connected, p.ID)
	}
	require.Contains(t, ids, claude)

	require.NoError(t, w.preferences.Save(t.Context(), domain.AgentProviderPreference{ProviderID: claude, Disabled: true}))
	require.Error(t, stages.Choices.RequireEnabled(t.Context(), claude))
	blocked, err := stages.Gate.Blocked(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, blocked, claude)
}

func TestStages_DefaultPermissionLevelRoundTripsThroughItsStore(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	require.NoError(t, stages.Defaults.Set(t.Context(), domain.PermissionLevels()[0]))

	got, err := stages.Defaults.Get(t.Context())
	require.NoError(t, err)
	assert.Equal(t, domain.PermissionLevels()[0], got)
	assert.Equal(t, domain.PermissionLevels()[0], w.defaults.rows[domain.DefaultPermissionLevelKey].Level)
}

func TestStages_ProbeExecutorResolvesThroughTheBinPathPort(t *testing.T) {
	w := newWorld(t)

	assert.Equal(t, os.Args[0], agent.StagesOf(w.agent).Probes.Executable("claude"))
}

func TestStages_LauncherRefusesAnEmptyCommand(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Launcher.Launch(t.Context(), nil, nil, "")

	require.ErrorIs(t, err, spawn.ErrEmptyCommand)
}

func TestStages_SlashProberRefusesADescriptorWithoutACatalog(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Slash.Probe(t.Context(), &descriptor.Descriptor{ID: "bare"}, discovery.ModelProbeOptions{})

	require.ErrorIs(t, err, discovery.ErrCatalogUnsupported)
}

func TestStages_InventoryServesTheDeclaredModelsOfAStaticDescriptor(t *testing.T) {
	w := newWorld(t)
	d := &descriptor.Descriptor{ID: "bare", Model: &descriptor.ModelSpec{Available: []string{"a", "b"}}}

	assert.Equal(t, []string{"a", "b"}, agent.StagesOf(w.agent).Inventory.Models(d))
}

func TestStages_PayloadsStoreToolInputAndResultInTheBlobs(t *testing.T) {
	w := newWorld(t)

	refs := agent.StagesOf(w.agent).Payloads.Put(t.Context(), &model.ToolEvent{Input: []byte("in"), Result: []byte("out")})

	input, err := w.blobs.Get(refs.Input)
	require.NoError(t, err)
	result, err := w.blobs.Get(refs.Result)
	require.NoError(t, err)
	assert.Equal(t, "in", string(input))
	assert.Equal(t, "out", string(result))
}

func TestStages_WriterAppendsTheDecidedRowsToTheLedger(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	row, err := ledger.NewRow(ledger.KindMove, "", "", ledger.Move{Phase: ledger.MoveRequested, RequestID: requestID})
	require.NoError(t, err)

	rows, err := stages.Writer.Do(t.Context(), "c1", decided{row}.decide)

	require.NoError(t, err)
	assert.Len(t, rows, 1)
	unlock, err := stages.Locks.Lock(t.Context(), "c1")
	require.NoError(t, err)
	unlock()
}

func TestStages_DraftsFoldDeltasIntoFeedDeltas(t *testing.T) {
	w := newWorld(t)

	got := agent.StagesOf(w.agent).Drafts.Observe("c1", "r1", transcript.RowDraftDelta{
		TurnID: "turn", ID: "x", Kind: transcript.KindToolOutput, Text: "out",
	})

	assert.NotNil(t, got)
}

func TestStages_DescriptorsAndLevelsAndOffersAreBuiltFromTheHome(t *testing.T) {
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)

	d, err := stages.Descriptors.Get(t.Context(), claude, nil)
	require.NoError(t, err)
	offered, err := stages.Offers.Providers(t.Context())
	require.NoError(t, err)

	assert.Equal(t, claude, d.ID)
	assert.NotEmpty(t, offered)
	assert.NotNil(t, stages.Levels)
	assert.NotNil(t, stages.Discovery)
}

type decided []ledger.Row

func (d decided) decide(
	ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return d, nil
}
