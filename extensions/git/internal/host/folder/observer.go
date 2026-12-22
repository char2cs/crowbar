package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Observer interface {
	Written(folder spec.Folder)
}
