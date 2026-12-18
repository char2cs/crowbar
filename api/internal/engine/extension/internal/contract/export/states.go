package export

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type States interface {
	CallState(
		built model.Context,
	) *callstate.State
	PrepareState(
		built model.Context,
	) *callstate.State
}
