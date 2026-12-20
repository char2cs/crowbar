package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

const surfaceBadges = "row.badges"

type Badges interface {
	Set(folder string, items []lock.Badge) error
	Clear(folder string) error
}

func NewBadges(imports Imports) Badges {
	return importedBadges{store: surface.Client{Imports: imports}}
}
