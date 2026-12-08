package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type FolderThread struct {
	ID     domain.ThreadID
	Space  string
	Folder string
	Cwd    string
}
