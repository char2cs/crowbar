package submit

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Call struct {
	Ext       extension.ID
	Submit    string
	Values    json.RawMessage
	Space     string
	Folder    string
	OwnerKey  string
	Thread    thread.ID
	Key       idempotency.Key
	Operation string
}
