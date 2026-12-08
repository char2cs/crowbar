package migration

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type pendingItem struct {
	key    string
	counts migrate.Counts
	folder folderItem
	op     *operation.Operation
}
