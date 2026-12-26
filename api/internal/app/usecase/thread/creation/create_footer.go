package creation

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CreateFooter struct {
	Ext    extension.ID
	Submit string
	Values json.RawMessage
}
