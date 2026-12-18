package creation

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CreateFooter struct {
	Ext    domain.ExtensionID
	Submit string
	Values json.RawMessage
}
