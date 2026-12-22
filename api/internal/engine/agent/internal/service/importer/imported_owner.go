package importer

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ImportedOwner struct {
	ID     thread.ID
	Space  string
	Folder string
}
