package migrate

type backupDue struct {
	step  Step
	copy  bool
	bytes int64
	free  uint64
	kept  string
	gone  string
	extra []string
}
