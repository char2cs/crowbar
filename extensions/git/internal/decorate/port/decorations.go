package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type Decorations interface {
	Set(
		target target.Target,
		surface string,
		items []view.Decoration,
	) error
	Clear(
		target target.Target,
		surface string,
	) error
}
