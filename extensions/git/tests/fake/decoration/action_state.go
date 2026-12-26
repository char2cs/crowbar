package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type ActionState struct {
	ID      string
	Enabled bool
	Checked *bool
	Label   *string
	Tooltip *string
	Params  []view.Pair
}
