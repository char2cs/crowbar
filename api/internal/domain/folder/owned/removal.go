package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type Removal struct {
	Owner   extension.ID
	Folder  folder.Folder
	Origin  origin.Origin
	Key     idempotency.Key
	Consent consent.DeleteConsent
}
