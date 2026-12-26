package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

type Declaration struct {
	ID        string
	Surface   string
	Placement string
	Label     string
	Icon      string
	Tooltip   string
	Order     string
	Parent    string
	On        string
	Input     *DirectoryInput
	Hold      bool
	Retry     bool
	Opens     *open.Contribution
	Confirm   *Confirm
}
