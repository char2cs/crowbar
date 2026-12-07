package command

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Intent struct {
	Origin        domain.Origin
	Action        *domainoperation.Action
	Consent       domainoperation.DeleteConsent
	ResumeConsent domainoperation.DeleteConsent
}
