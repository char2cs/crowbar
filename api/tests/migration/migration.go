package migration

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

type Migration struct {
	Home     home.Home
	Want     CorpusCounts
	Recorder *Recorder
	world    legacyWorld
}

const (
	HandoffPrefix = "handoff:"
	HandoffLocks  = "locks/"
	HandoffMoves  = "move/"
	homeToken     = "<home>"
)

func NewMigration(
	t *testing.T,
	root string,
	spec CorpusSpec,
) Migration {
	t.Helper()
	want, err := GenerateCorpus(t.Context(), root, spec)
	require.NoError(t, err)
	h, err := home.At(root)
	require.NoError(t, err)
	return Migration{Home: h, Want: want, Recorder: NewRecorder(), world: readWorld(t, h)}
}

func (u Migration) Run(
	ctx context.Context,
	t *testing.T,
) error {
	t.Helper()
	sess, err := legacy.Begin(ctx, u.Home, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := u.world.impls(u.Recorder)
	if err := sess.RunPreOpen(ctx, impls); err != nil {
		return err
	}
	return sess.RunPostOpen(ctx, impls)
}

func (u Migration) Reported(
	t *testing.T,
) (
	counts legacy.ReportCounts,
) {
	t.Helper()
	total := migrate.Counts{}
	for _, runs := range migratetest.Applied(t, u.Home) {
		for _, step := range runs {
			total.Add(step)
		}
	}
	counts, err := legacy.ReportCountsOf(total, u.world.snapshot)
	require.NoError(t, err)
	return counts
}

func (u Migration) Keys() (
	keys []string,
) {
	for key := range u.Recorder.Puts {
		keys = append(keys, strings.ReplaceAll(key, u.Home.Root(), homeToken))
	}
	slices.Sort(keys)
	return keys
}
