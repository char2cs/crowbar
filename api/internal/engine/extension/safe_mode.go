package extension

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type SafeMode struct {
	Active bool
	Blamed []extension.ID
}

func (e *Extension) SafeMode() SafeMode {
	held := e.bootBlame.Load()
	if held == nil {
		return SafeMode{}
	}
	return SafeMode{Active: held.Active, Blamed: slices.Clone(held.Blamed)}
}

func (e *Extension) keepBlame(
	blamed []extension.ID,
) {
	e.bootBlame.Store(&SafeMode{Active: len(blamed) > 0, Blamed: slices.Clone(blamed)})
}
