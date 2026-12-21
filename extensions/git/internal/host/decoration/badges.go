package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

type Badges interface {
	Set(folder string, items []badge.Badge) error
	Clear(folder string) error
}

func NewBadges(imports surface.Imports) Badges {
	return adapter.Badges{Store: surface.Client{Imports: imports}}
}
