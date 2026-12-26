package report

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type StepPlan struct {
	Step step.Step
	Plan change.Plan
}
