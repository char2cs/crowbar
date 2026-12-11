package reconcile

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type RetryRun struct {
	Folder domainfolder.Folder
	Origin domain.Origin
	Key    domain.IdempotencyKey
	State  json.RawMessage
}
