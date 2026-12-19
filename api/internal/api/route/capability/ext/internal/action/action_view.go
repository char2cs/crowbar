package action

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type actionView struct {
	Value string                `json:"value"`
	Then  *model.ActionFollowUp `json:"then,omitempty"`
}
