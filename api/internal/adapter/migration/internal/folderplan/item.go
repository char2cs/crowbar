package folderplan

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Item struct {
	Key        string
	Counts     tally.Counts
	Folder     folder.Folder
	Icon       []byte
	Allocation string
	Mint       thread.ID
	flattened  bool
}
