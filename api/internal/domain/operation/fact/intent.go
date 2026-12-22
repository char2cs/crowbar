package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type Intent struct {
	Origin        event.Origin
	Action        *call.Action
	Consent       consent.DeleteConsent
	ResumeConsent consent.DeleteConsent
}
