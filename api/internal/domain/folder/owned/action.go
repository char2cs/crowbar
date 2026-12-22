package owned

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type Action struct {
	Owner     extension.ID
	Folder    folder.Folder
	Action    string
	Values    string
	Origin    event.Origin
	Key       idempotency.Key
	Consent   consent.DeleteConsent
	Operation string
	State     json.RawMessage
}
