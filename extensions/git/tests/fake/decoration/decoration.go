package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Decoration struct {
	Subtitle *view.Subtitle
	Badge    *Badge
	Chip     *Chip
	Notice   *view.Notice
	Actions  []ActionState
}
