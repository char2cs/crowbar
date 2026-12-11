package extension

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type SafeMode struct {
	Active bool
	Blamed []domain.ExtensionID
}

func (e *Extension) SafeMode() SafeMode {
	held := e.bootBlame.Load()
	if held == nil {
		return SafeMode{}
	}
	return SafeMode{Active: held.Active, Blamed: slices.Clone(held.Blamed)}
}

func (e *Extension) keepBlame(
	blamed []domain.ExtensionID,
) {
	e.bootBlame.Store(&SafeMode{Active: len(blamed) > 0, Blamed: slices.Clone(blamed)})
}
