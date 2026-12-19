package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type listBody struct {
	Extensions []model.ExtensionView `json:"extensions"`
	SafeMode   model.SafeModeView    `json:"safeMode"`
}
