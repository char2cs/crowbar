package reading

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Snapshot struct {
	Rev     int64
	Offsets structure.ReadOffsets
	Tree    model.TreeView
}
