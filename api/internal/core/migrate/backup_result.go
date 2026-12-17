package migrate

type backupResult struct {
	Path   string
	Bytes  int64
	Packed int64
}
