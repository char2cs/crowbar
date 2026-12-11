package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceRemoval struct {
	Owner   domain.ExtensionID
	Folder  domainfolder.Folder
	Origin  domain.Origin
	Key     domain.IdempotencyKey
	Consent domainoperation.DeleteConsent
}
