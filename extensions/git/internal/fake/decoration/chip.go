package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

type Chip struct {
	Icon     *string
	Segments []view.Segment
	Tooltip  *string
	Action   *string
}
