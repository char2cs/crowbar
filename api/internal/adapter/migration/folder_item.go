package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type folderItem struct {
	key        string
	counts     migrate.Counts
	folder     folder.Folder
	icon       []byte
	allocation string
	mint       domain.ThreadID
	flattened  bool
}
