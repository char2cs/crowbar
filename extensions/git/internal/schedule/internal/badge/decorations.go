package badge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type Decorations interface {
	Get(
		target row.Target,
		surface string,
	) []Decoration
	Clear(
		target row.Target,
		surface string,
	) error
}
