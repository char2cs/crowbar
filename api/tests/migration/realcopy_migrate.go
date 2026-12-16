package migration

import "testing"

func (c RealcopyStore) Migrate(
	t *testing.T,
) (
	reported ReportCounts,
	err error,
) {
	t.Helper()
	run := Migration{Home: c.Home, Recorder: NewRecorder(), world: readWorld(t, c.Home)}
	if err = run.Run(t.Context(), t); err != nil {
		return ReportCounts{}, err
	}
	return run.Reported(t), nil
}
