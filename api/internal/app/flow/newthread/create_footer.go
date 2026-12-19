package newthread

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CreateFooter struct {
	Ext    extension.ID    `json:"ext"`
	Submit string          `json:"submit"`
	Values json.RawMessage `json:"values,omitempty"`
}
