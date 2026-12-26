package preflight

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/disk"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

type diskProbe struct {
	free uint64
	err  error
}

func (d diskProbe) freeBytes(
	string,
) (
	uint64,
	error,
) {
	return d.free, d.err
}

func diskOf(
	free uint64,
) disk.FreeBytesFunc {
	return diskProbe{free: free}.freeBytes
}

func TestDueBackup(t *testing.T) {
	rewriting := []change.Plan{{RewritesState: true, BacksUp: []string{"chats/*"}}}
	pending := []step.Step{{Number: 1, Name: "s"}}

	t.Run("no plan rewrites state", func(t *testing.T) {
		got, err := DueBackup(testutil.FixtureHome(t), outcome.Of(nil), diskOf(1<<40), pending, []change.Plan{{}})

		require.NoError(t, err)
		assert.Equal(t, Due{}, got)
	})

	t.Run("state to copy with room", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "state/a.db", "abc")

		got, err := DueBackup(h, outcome.Of(nil), diskOf(1<<40), pending, rewriting)

		require.NoError(t, err)
		assert.True(t, got.Copy)
		assert.Equal(t, int64(3), got.Bytes)
		assert.Equal(t, uint64(1<<40), got.Free)
		assert.Equal(t, []string{"chats/*"}, got.Extra)
	})

	t.Run("nothing in state to copy", func(t *testing.T) {
		got, err := DueBackup(testutil.FixtureHome(t), outcome.Of(nil), diskOf(1<<40), pending, rewriting)

		require.NoError(t, err)
		assert.False(t, got.Copy)
	})

	t.Run("a backup an earlier attempt took is kept", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "migrate/backups/kept.tar.gz", "x")
		kept := h.MigrateDir() + "/backups/kept.tar.gz"
		v := outcome.Of([]ledger.Record{{Kind: ledger.KindBackup, Run: "r0", Path: kept}})

		got, err := DueBackup(h, v, diskOf(0), pending, rewriting)

		require.NoError(t, err)
		assert.Equal(t, "r0", got.Kept)
		assert.False(t, got.Copy)
	})

	t.Run("a backup that is gone is taken again", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "state/a.db", "abc")
		gone := h.MigrateDir() + "/backups/gone.tar.gz"
		v := outcome.Of([]ledger.Record{{Kind: ledger.KindBackup, Run: "r0", Path: gone}})

		got, err := DueBackup(h, v, diskOf(1<<40), pending, rewriting)

		require.NoError(t, err)
		assert.Equal(t, gone, got.Gone)
		assert.True(t, got.Copy)
	})

	t.Run("a failing disk probe is a preflight fault", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "state/a.db", "abc")
		probe := errors.New("statfs unavailable")

		_, err := DueBackup(h, outcome.Of(nil), diskProbe{err: probe}.freeBytes, pending, rewriting)

		var fault *halt.Fault
		require.ErrorAs(t, err, &fault)
		assert.Equal(t, halt.Preflight, fault.Reason)
		assert.ErrorIs(t, err, probe)
	})
}
