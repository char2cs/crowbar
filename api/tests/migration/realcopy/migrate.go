package realcopy

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration"

	"github.com/char2cs/crowbar/api/tests/migration/world"
)

func (c Store) Migrate(
	t *testing.T,
) (
	reported world.ReportCounts,
	err error,
) {
	t.Helper()
	run := migration.OpenMigration(t, c.Home)
	if err = run.Run(t.Context(), t); err != nil {
		return world.ReportCounts{}, err
	}
	return run.Reported(t), nil
}
