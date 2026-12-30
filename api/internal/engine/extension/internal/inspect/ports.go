package inspect

import (
	"log/slog"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Registry    registry.Registry
	Containment containment.Containment
	Hosts       host.Table
	StatusLines logstatus.Book
	Decorations decoration.Store
	Constraints constraint.Store
	Cache       interface {
		CacheEntries() (
			count int,
			err error,
		)
	}
	Broker     broker.Broker
	ToolLimits port.ToolLimits
	SafeMode   *atomic.Pointer[health.SafeMode]
	Logger     *slog.Logger
}
