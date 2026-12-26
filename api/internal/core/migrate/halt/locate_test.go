package halt

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ledger"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLocate(t *testing.T) {
	t.Run("a bare home names no ledger and no backup", func(t *testing.T) {
		h := testutil.FixtureHome(t)

		got := Locate(h, 3, 1, outcome.Of(nil), LayoutNewer, "m")

		assert.Equal(t, &Halt{Reason: LayoutNewer, Message: "m", Layout: 1, Known: 3}, got)
	})

	t.Run("a ledger on disk is named", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "migrate/ledger.jsonl", "")

		got := Locate(h, 1, 1, outcome.Of(nil), IOFailed, "m")

		assert.Equal(t, ledger.Path(h), got.Ledger)
	})

	t.Run("a backup in force that is on disk is named in the message", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		testutil.WriteFile(t, h, "migrate/backups/b.tar.gz", "x")
		path := h.MigrateDir() + "/backups/b.tar.gz"
		v := outcome.Of([]ledger.Record{{Kind: ledger.KindBackup, Run: "r", Path: path}})

		got := Locate(h, 1, 1, v, StepFailed, "m")

		assert.Equal(t, path, got.Backup)
		assert.Equal(t, "m (your data from before this migration is backed up in "+path+")", got.Message)
	})

	t.Run("a backup that is gone is not named", func(t *testing.T) {
		h := testutil.FixtureHome(t)
		v := outcome.Of([]ledger.Record{{Kind: ledger.KindBackup, Run: "r", Path: h.Root() + "/gone.tar.gz"}})

		got := Locate(h, 1, 1, v, StepFailed, "m")

		assert.Empty(t, got.Backup)
		assert.Equal(t, "m", got.Message)
	})
}
