package request

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Footer struct {
	Ext    extension.ID    `json:"ext"`
	Submit string          `json:"submit"`
	Values json.RawMessage `json:"values,omitempty"`
}
