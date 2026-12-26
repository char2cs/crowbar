package report

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/outcome"
)

type Report struct {
	Home          string
	Layout, Known int
	LockHeld      bool
	Steps         []StepPlan
	Backup        BackupPlan
	Last          *outcome.Summary
	Backups       []BackupFile
	RestoreNote   string
}
