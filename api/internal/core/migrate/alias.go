package migrate

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/checkpoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/impl"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/lock"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/option"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/session"
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/step"
)

type (
	Action      = change.Action
	Catalog     = catalog.Catalog
	Checkpoints = checkpoint.Checkpoints
	Counts      = count.Counts
	Env         = step.Env
	Halt        = halt.Halt
	ID          = ident.ID
	Impl        = impl.Impl
	Impls       = impl.Impls
	Marks       = count.Marks
	Note        = count.Note
	Options     = option.Options
	Phase       = step.Phase
	Plan        = change.Plan
	Report      = report.Report
	Session     = session.Session
	Step        = step.Step
)

const (
	Convert = change.Convert
	Delete  = change.Delete
	Record  = change.Record
	Unknown = change.Unknown

	PreOpen  = step.PreOpen
	PostOpen = step.PostOpen

	HaltIOFailed    = halt.IOFailed
	HaltLayoutNewer = halt.LayoutNewer
	HaltPlanFailed  = halt.PlanFailed
	HaltStepFailed  = halt.StepFailed
)

var ErrHomeLocked = lock.ErrHomeLocked
