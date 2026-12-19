package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
)

type ActionState struct {
	ID      string
	Enabled bool
	Checked *bool
	Label   *string
	Tooltip *string
	Params  []pair.Pair
}
