package intake

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadWrite struct {
	Record    thread.Record
	Placement folder.Placement
}
