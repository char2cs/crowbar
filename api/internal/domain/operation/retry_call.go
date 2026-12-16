package operation

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type RetryCall struct {
	Ext        domain.ExtensionID
	Submit     string
	Values     json.RawMessage
	Space      string
	Folder     string
	OwnerKey   string
	Thread     domain.ThreadID
	Pending    domain.ThreadID
	RetryOf    string
	RetryState json.RawMessage
	Key        domain.IdempotencyKey
	Operation  string
	Origin     domain.Origin
	Consent    DeleteConsent
}
