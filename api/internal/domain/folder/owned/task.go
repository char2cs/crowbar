package owned

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type Task struct {
	Operation operation.Operation
	Folder    folder.Folder
	Origin    event.Origin
	Key       idempotency.Key
	State     json.RawMessage
	Consent   consent.DeleteConsent
}
