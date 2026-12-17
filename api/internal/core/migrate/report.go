package migrate

type Report struct {
	Home          string
	Layout, Known int
	LockHeld      bool
	Steps         []StepPlan
	Backup        BackupPlan
	Last          *RunSummary
	Backups       []BackupFile
	RestoreNote   string
}
