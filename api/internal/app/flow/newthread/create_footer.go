package newthread

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CreateFooter struct {
	Ext    domain.ExtensionID `json:"ext"`
	Submit string             `json:"submit"`
	Values json.RawMessage    `json:"values,omitempty"`
}
