package inspect

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Registry    registry.Registry
	Containment containment.Containment
	Hosts       host.Table
	StatusLines logstatus.Book
	Decorations interface {
		Snapshot(
			ctx context.Context,
			spaceID string,
		) (
			snapshot stored.Snapshot,
			err error,
		)
	}
	Constraints interface {
		Constraints(
			ctx context.Context,
			owner string,
			folderKey string,
		) (
			rules []constraint.Rule,
			err error,
		)
		ByFolder(
			ctx context.Context,
			owner string,
		) (
			rules map[string][]constraint.Rule,
			err error,
		)
	}
	Cache interface {
		CacheEntries() (
			count int,
			err error,
		)
	}
	Broker     broker.Broker
	ToolLimits port.ToolLimits
	SafeMode   *atomic.Pointer[health.SafeMode]
}
