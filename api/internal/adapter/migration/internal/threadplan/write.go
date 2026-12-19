package threadplan

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Write struct {
	Record    Record
	Placement folder.Placement
}
