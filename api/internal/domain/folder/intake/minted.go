package intake

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Minted struct {
	ID     thread.ID
	Space  string
	Folder string
	Cwd    string
}
