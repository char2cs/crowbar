package migration

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/migration/corpus"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/char2cs/crowbar/api/tests/migration/destination"

	"github.com/stretchr/testify/require"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/tests/migration/world"

	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

type Migration struct {
	Home     home.Home
	Want     plan.Counts
	Recorder *destination.Recorder
	world    world.World
}

const (
	homeToken = "<home>"
)

func NewMigration(
	t *testing.T,
	root string,
	spec plan.Spec,
) Migration {
	t.Helper()
	want, err := corpus.Generate(t.Context(), root, spec)
	require.NoError(t, err)
	h, err := home.At(root)
	require.NoError(t, err)
	u := OpenMigration(t, h)
	u.Want = want
	return u
}

func OpenMigration(
	t *testing.T,
	h home.Home,
) Migration {
	t.Helper()
	return Migration{Home: h, Recorder: destination.NewRecorder(), world: ReadWorld(t, h)}
}

func (u Migration) Run(
	ctx context.Context,
	t *testing.T,
) error {
	t.Helper()
	sess, err := legacy.Begin(ctx, u.Home, migrateapply.Options{Version: "v-test"})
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
	counts world.ReportCounts,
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
	w world.World,
) {
	t.Helper()
	w, err := world.Read(t.Context(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, w.Close()) })
	return w
}

func sessionsOf(
	r *destination.Recorder,
) world.Sessions {
	return world.Sessions{
		Space:     destination.SpaceSession{Recorder: r},
		Folder:    r,
		Pending:   r,
		Thread:    r,
		Drop:      r,
		Terminals: r,
		Handoff:   r,
		Moves:     r,
		Clock:     destination.FixedClock{At: time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)},
	}
}
