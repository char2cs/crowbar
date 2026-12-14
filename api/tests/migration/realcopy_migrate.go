package migration

import (
	"testing"

	legacy "github.com/char2cs/crowbar/api/internal/adapter/migration"
)

func (c RealcopyStore) Migrate(
	t *testing.T,
) (
	reported legacy.ReportCounts,
	err error,
) {
	t.Helper()
	run := Migration{Home: c.Home, Recorder: NewRecorder(), world: readWorld(t, c.Home)}
	if err = run.Run(t.Context(), t); err != nil {
		return legacy.ReportCounts{}, err
	}
	return run.Reported(t), nil
}
