package constraint

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Rule struct {
	On     Op     `json:"on"`
	Effect Effect `json:"effect"`
	Reason string `json:"reason"`
	Then   string `json:"then,omitempty"`
}

func (r Rule) Refusal(
	extension string,
) error {
	return model.Refused{Reason: extension + ": " + r.Reason}
}
