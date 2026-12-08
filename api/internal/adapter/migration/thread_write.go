package migration

import "github.com/char2cs/crowbar/api/internal/domain/folder"

type ThreadWrite struct {
	Record    ThreadRecord
	Placement folder.Placement
}
