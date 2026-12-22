package migration

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/destination"

	"github.com/char2cs/crowbar/api/tests/migration/world"
)

func (c RealcopyStore) Migrate(
	t *testing.T,
) (
	reported world.ReportCounts,
	err error,
) {
	t.Helper()
	run := Migration{Home: c.Home, Recorder: destination.NewRecorder(), world: ReadWorld(t, c.Home)}
	if err = run.Run(t.Context(), t); err != nil {
		return world.ReportCounts{}, err
	}
	return run.Reported(t), nil
}
