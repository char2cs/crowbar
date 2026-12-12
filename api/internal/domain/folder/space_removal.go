package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceRemoval struct {
	Owner   domain.ExtensionID
	Folder  Folder
	Origin  domain.Origin
	Key     domain.IdempotencyKey
	Consent operation.DeleteConsent
}
