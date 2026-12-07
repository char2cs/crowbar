package model

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type FolderSpec struct {
	SpaceID   string
	Key       FolderKey
	Parent    FolderKey
	Path      string
	Style     folder.Style
	State     folder.State
	ForThread domain.ThreadID
}
