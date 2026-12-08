package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type ExportMigrateRequest struct {
	Extension domain.ExtensionID
	From      uint32
	Instance  runtime.Instance
}
