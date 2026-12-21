package migration

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/legacyworld"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratesetting "github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

type Migration struct {
	Home     home.Home
	Want     CorpusCounts
	Recorder *Recorder
	world    legacyworld.World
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
	return Migration{Home: h, Want: want, Recorder: NewRecorder(), world: ReadWorld(t, h)}
}

func (u Migration) Run(
	ctx context.Context,
	t *testing.T,
) error {
	t.Helper()
	sess, err := legacy.Begin(ctx, u.Home, migratesetting.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := u.world.Impls(sessionsOf(u.Recorder))
	if err := sess.RunPreOpen(ctx, impls); err != nil {
		return err
	}
	return sess.RunPostOpen(ctx, impls)
}

func (u Migration) Reported(
	t *testing.T,
) (
	counts legacyworld.ReportCounts,
) {
	t.Helper()
	total := tally.Counts{}
	for _, runs := range migratetest.Applied(t, u.Home) {
		for _, step := range runs {
			total.Add(step)
		}
	}
	counts, err := u.world.ReportCounts(total)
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

func ReadWorld(
	t *testing.T,
	h home.Home,
) (
	w legacyworld.World,
) {
	t.Helper()
	w, err := legacyworld.Read(t.Context(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, w.Close()) })
	return w
}

func sessionsOf(
	r *Recorder,
) legacyworld.Sessions {
	return legacyworld.Sessions{
		Space:   spaceSession{r},
		Folder:  r,
		Pending: r,
		Thread:  r,
		Drop:    r,
		Handoff: r,
		Moves:   r,
		Clock:   fixedClock{at: time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)},
	}
}
