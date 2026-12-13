package agent

import "github.com/char2cs/crowbar/api/internal/domain"

type ImportedOwner struct {
	ID     domain.ThreadID
	Space  string
	Folder string
}
