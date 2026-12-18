package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Thread struct {
	ID     domain.ThreadID
	Space  string
	Folder string
	Cwd    string
}
