package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Thread struct {
	ID     thread.ID
	Space  string
	Folder string
	Cwd    string
}
