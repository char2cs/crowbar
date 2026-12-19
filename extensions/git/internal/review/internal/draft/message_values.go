package draft

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/value"
)

type MessageValues struct {
	value.ThreadValues
	Message string `json:"message"`
}
