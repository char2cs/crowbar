package folderplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Item struct {
	Key        string
	Counts     migrate.Counts
	Folder     folder.Folder
	Icon       []byte
	Allocation string
	Mint       domain.ThreadID
	flattened  bool
}
