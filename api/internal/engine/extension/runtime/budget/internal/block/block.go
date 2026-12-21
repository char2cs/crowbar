package block

import "slices"

func names() (blocking []string) {
	return []string{
		ProcessRun,
		ProcessRead,
		ProcessWait,
		NetFetch,
		SecretGet,
		SecretSet,
		FsRead,
		FsWrite,
		ClockWaiting,
	}
}

func Is(name string) (blocking bool) {
	return slices.Contains(names(), name)
}
