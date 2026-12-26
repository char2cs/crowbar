package migrator

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

type ExportMigrateRequest struct {
	Extension extension.ID
	From      uint32
	To        int
	Instance  guest.Instance
}
