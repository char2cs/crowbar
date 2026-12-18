package report

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

type StepPlan struct {
	Step step.Step
	Plan change.Plan
}
