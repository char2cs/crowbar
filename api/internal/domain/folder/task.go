package folder

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Task struct {
	Operation operation.Operation
	Folder    Folder
	Origin    domain.Origin
	Key       domain.IdempotencyKey
	State     json.RawMessage
	Consent   operation.DeleteConsent
}
