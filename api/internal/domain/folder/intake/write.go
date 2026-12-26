package intake

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Write struct {
	Folder     folder.Folder
	Allocation string
	Image      []byte
}
