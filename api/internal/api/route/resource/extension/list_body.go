package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
)

type listBody struct {
	Extensions []extensionview.View       `json:"extensions"`
	SafeMode   extensionview.SafeModeView `json:"safeMode"`
}
