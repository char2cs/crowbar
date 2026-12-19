package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type folderItem struct {
	key        string
	counts     migrate.Counts
	folder     folder.Folder
	icon       []byte
	allocation string
	mint       thread.ID
	flattened  bool
}
