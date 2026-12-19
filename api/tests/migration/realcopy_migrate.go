package migration

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/legacyworld"
)

func (c RealcopyStore) Migrate(
	t *testing.T,
) (
	reported legacyworld.ReportCounts,
	err error,
) {
	t.Helper()
	run := Migration{Home: c.Home, Recorder: NewRecorder(), world: ReadWorld(t, c.Home)}
	if err = run.Run(t.Context(), t); err != nil {
		return legacyworld.ReportCounts{}, err
	}
	return run.Reported(t), nil
}
