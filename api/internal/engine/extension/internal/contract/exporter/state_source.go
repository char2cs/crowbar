package exporter

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type stateSource interface {
	CallState(
		built model.Context,
	) *callstate.CallState
	PrepareState(
		built model.Context,
	) *callstate.CallState
}
