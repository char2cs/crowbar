package report

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/run"
)

type Report struct {
	Home          string
	Layout, Known int
	LockHeld      bool
	Steps         []StepPlan
	Backup        BackupPlan
	Last          *run.Summary
	Backups       []BackupFile
	RestoreNote   string
}
