package call

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type RetryCall struct {
	Ext        extension.ID
	Submit     string
	Values     json.RawMessage
	Space      string
	Folder     string
	OwnerKey   string
	Thread     thread.ID
	Pending    thread.ID
	RetryOf    string
	RetryState json.RawMessage
	Key        idempotency.Key
	Operation  string
	Origin     origin.Origin
	Consent    consent.DeleteConsent
}
