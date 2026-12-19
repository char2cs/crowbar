package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Snapshot struct {
	Tree   tree.Tree
	Rev    int64
	Offset int64
}
