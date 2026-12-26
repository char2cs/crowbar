package operationhost

import (
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type operationsStart struct {
	Kind   operation.Kind
	Label  string
	Folder model.FolderKey
	Thread thread.ID
}
