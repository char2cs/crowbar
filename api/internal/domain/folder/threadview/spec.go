package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Spec struct {
	SpaceID  string
	Folder   folder.Key
	Prompt   string
	Provider string
}
