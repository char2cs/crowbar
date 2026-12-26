package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type FolderEditor struct {
	folder.Reader
	folder.Writer
	folder.Reviser
}
