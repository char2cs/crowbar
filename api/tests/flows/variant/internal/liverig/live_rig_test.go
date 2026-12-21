package liverig_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
)

func TestNewLiveRigPreparesFixturesAndAServer(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	require.DirExists(t, filepath.Join(rig.Fixtures, "spaces", "main"))
	require.FileExists(t, filepath.Join(rig.Fixtures, "providers", "scripted.yaml"))
	require.NotEmpty(t, rig.Address)
	require.Empty(t, rig.Leftovers())
	require.NoError(t, os.WriteFile(filepath.Join(rig.Scratch, "left"), nil, 0o600))
	require.Equal(t, []string{"left"}, rig.Leftovers())
}

func TestLiveRigStartUsesTheSuccessorAddressAfterTheFirstEngine(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	rig.Successor = liverig.NewLiveRig(t)
	for range 2 {
		home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
		require.NoError(t, err)
		_, err = rig.Start(context.Background(), engine.Spec{Home: home})
		require.NoError(t, err)
	}
	require.Equal(t, rig.Address, rig.Engines[0].Address())
	require.Equal(t, rig.Successor.Address, rig.Engines[1].Address())
}

func TestLiveRigConfigAndOpenProduceALiveSession(t *testing.T) {
	rig := liverig.NewLiveRig(t)
	cfg := rig.Config()
	require.FileExists(t, cfg.Binary.Path)
	require.Equal(t, rig.Scratch, cfg.Scratch)
	session := rig.Open(t, liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady))
	require.NotNil(t, session.Close)
	require.NoError(t, session.Close(context.Background()))
}
