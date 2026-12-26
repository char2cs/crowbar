package call

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
)

type HoldRequest struct {
	ID            string
	Action        string
	Space         string
	Folder        string
	Values        json.RawMessage
	Consent       consent.DeleteConsent
	ResumeConsent consent.DeleteConsent
}
