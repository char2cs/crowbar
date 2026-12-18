package pendingplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folderplan"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Item struct {
	Key    string
	Counts migrate.Counts
	Folder folderplan.Item
	Op     *operation.Operation
}
