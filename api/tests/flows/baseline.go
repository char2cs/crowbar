package flow

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	EnvBaseline = "CROWBAR_FLOWS_BASELINE"

	newSurfaceArea = "EXT"
)

var ErrNotInBaseline = errors.New("flow: n/a in the develop baseline, its surface does not exist there")

func Baseline(
	settings choice.Settings,
) choice.Settings {
	settings.Version = daemon.V0
	return settings
}

func PlanBaseline(
	fsys fs.FS,
	now time.Time,
	settings choice.Settings,
) (
	jobs []verdict.Job,
	notApplicable []verdict.Outcome,
	err error,
) {
	planned, err := Plan(fsys, now, Baseline(settings))
	if err != nil {
		return nil, nil, err
	}
	for _, job := range planned {
		if job.Case.ID.Area() != newSurfaceArea {
			jobs = append(jobs, job)
			continue
		}
		reason := fmt.Errorf("%s %s: %w: %w", job.Case.ID, job.Case.Name(), verdict.ErrSkipped, ErrNotInBaseline)
		notApplicable = append(notApplicable, verdict.Outcome{Job: job, Status: verdict.StatusSkipped, Err: reason})
	}
	return jobs, notApplicable, nil
}
