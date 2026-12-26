package draft

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/input"
)

type MessageValues struct {
	input.ThreadValues
	Message string `json:"message"`
}
