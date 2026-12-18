package decoration

import "github.com/char2cs/crowbar/extensions/git/internal/fake/view"

type decorationSlot struct {
	target  view.Target
	surface string
}
