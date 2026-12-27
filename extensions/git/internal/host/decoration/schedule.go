package decoration

import (
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Schedule interface {
	Clear(target row.Target, surface string) error
}
