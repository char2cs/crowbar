package running

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
)

type Ports struct {
	Admit       func(id extension.ID) error
	Name        func(id extension.ID) string
	Hosts       host.Table
	Reader      release.Reader
	Wasm        instance.Runtime
	Contract    contract.Contract
	Imports     *contract.ImportPorts
	Clock       clock.Clock
	Reporter    report.Sink
	Inflight    inflight.Inflight
	Containment containment.Containment
}
