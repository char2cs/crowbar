package folder

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Snapshot struct {
	Tree   domainfolder.Tree
	Rev    int64
	Offset int64
}
