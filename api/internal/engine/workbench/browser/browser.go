package browser

import (
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/model"
)

var (
	ErrNoDesktop = errors.New(
		"browser: the Crowbar desktop app is not connected; browser tools only work while it is running",
	)
	ErrUnknownTab = errors.New("browser: no such tab in this chat; list the tabs with browser_tabs")
)

func New() (
	bridge Bridge,
) {
	return model.New(time.After, ErrNoDesktop, ErrUnknownTab)
}
