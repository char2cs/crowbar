package spawnrunfix

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiprocfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/assemblefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (h *spawnHarness) serveBin() port.BinPath {
	if h.ApiTransport {
		return assemblefix.SelfBinPath{}
	}
	return apiprocfix.FakeBinPath{}
}
