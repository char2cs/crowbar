package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Schedule interface {
	Get(target row.Target, surface string) (items []badge.Decoration)
	Clear(target row.Target, surface string) error
}

func NewSchedule(imports surface.Imports) Schedule {
	return adapter.Schedule{Store: surface.Client{Imports: imports}}
}
