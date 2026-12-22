package surface

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type Client interface {
	Get(
		target types.Target,
		surface string,
	) []types.Decoration
	Set(
		target types.Target,
		surface string,
		items []types.Decoration,
	) error
	Clear(
		target types.Target,
		surface string,
	) error
}
