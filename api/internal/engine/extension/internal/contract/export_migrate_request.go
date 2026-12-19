package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type ExportMigrateRequest struct {
	Extension extension.ID
	From      uint32
	Instance  runtime.Instance
}
