package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type FolderMover struct {
	folder.Reader
	folder.Reviser
}
