package command

import (
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type Intent struct {
	Origin        origin.Origin
	Action        *domainoperation.Action
	Consent       consent.DeleteConsent
	ResumeConsent consent.DeleteConsent
}
