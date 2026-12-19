package extui

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type ActionResult struct {
	Value string
	Then  *model.ActionFollowUp
}
