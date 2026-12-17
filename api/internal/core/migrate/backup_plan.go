package migrate

type BackupPlan struct {
	Required  bool
	Bytes     int64
	FreeBytes uint64
	Kept      string
}
