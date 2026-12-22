package action

import (
	"github.com/char2cs/crowbar/api/internal/app/model/followupview"
)

type actionView struct {
	Value string             `json:"value"`
	Then  *followupview.View `json:"then,omitempty"`
}
