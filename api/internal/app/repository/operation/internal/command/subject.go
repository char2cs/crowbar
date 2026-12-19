package command

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Subject struct {
	Space  string
	Folder string
	Thread thread.ID
}
