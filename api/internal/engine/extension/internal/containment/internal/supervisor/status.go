package supervisor

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
)

type Status interface {
	Status(id extension.ID) crash.Status
	Latency(id extension.ID) (p50, p95 time.Duration)
}
