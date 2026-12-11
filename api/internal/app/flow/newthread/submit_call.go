package newthread

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type SubmitCall struct {
	Ext       domain.ExtensionID
	Submit    string
	Values    json.RawMessage
	Space     string
	Folder    string
	Thread    domain.ThreadID
	Key       domain.IdempotencyKey
	Operation string
}
