package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type Removal struct {
	Owner   extension.ID
	Folder  folder.Folder
	Origin  event.Origin
	Key     idempotency.Key
	Consent consent.DeleteConsent
}
