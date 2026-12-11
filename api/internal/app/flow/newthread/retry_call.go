package newthread

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetryCall struct {
	Ext        domain.ExtensionID
	Submit     string
	Values     json.RawMessage
	Space      string
	Folder     string
	Thread     domain.ThreadID
	Pending    domain.ThreadID
	RetryOf    string
	RetryState json.RawMessage
	Key        domain.IdempotencyKey
	Operation  string
	Origin     domain.Origin
	Consent    domainoperation.DeleteConsent
}
