package decoration

import (
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Schedule interface {
	Get(target row.Target, surface string) (items []badge.Decoration)
	Clear(target row.Target, surface string) error
}
