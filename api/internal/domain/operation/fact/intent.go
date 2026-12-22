package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type Intent struct {
	Origin        event.Origin
	Action        *domainoperation.Action
	Consent       consent.DeleteConsent
	ResumeConsent consent.DeleteConsent
}
