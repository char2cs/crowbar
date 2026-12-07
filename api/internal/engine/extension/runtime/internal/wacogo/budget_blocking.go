package wacogo

import "slices"

const (
	importProcessRun   = "process.run"
	importProcessRead  = "process.read"
	importProcessWait  = "process.wait"
	importNetFetch     = "net.fetch"
	importSecretGet    = "secret.get"
	importSecretSet    = "secret.set"
	importFsRead       = "fs.read"
	importFsWrite      = "fs.write"
	importClockWaiting = "clock.wait"
)

func blockingImports() (names []string) {
	return []string{
		importProcessRun,
		importProcessRead,
		importProcessWait,
		importNetFetch,
		importSecretGet,
		importSecretSet,
		importFsRead,
		importFsWrite,
		importClockWaiting,
	}
}

func isBlockingImport(name string) (blocking bool) {
	return slices.Contains(blockingImports(), name)
}
