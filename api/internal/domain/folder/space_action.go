package folder

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceAction struct {
	Owner     domain.ExtensionID
	Folder    Folder
	Action    string
	Values    string
	Origin    domain.Origin
	Key       domain.IdempotencyKey
	Consent   operation.DeleteConsent
	Operation string
	State     json.RawMessage
}
