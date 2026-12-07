package migrate

type checked struct {
	plans  []Plan
	backup backupDue
}
