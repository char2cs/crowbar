package badge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Decorations interface {
	Clear(
		target row.Target,
		surface string,
	) error
}
