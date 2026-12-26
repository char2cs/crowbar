package pendingplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Item struct {
	Key    string
	Counts tally.Counts
	Folder folderplan.Item
	Op     *operation.Operation
}
