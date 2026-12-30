package alarm

import (
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	store "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Ports struct {
	Writer      store.Writer
	Reader      store.Reader
	Timer       broker.AlarmTimer
	Zone        clock.Zone
	Now         func() time.Time
	Identifiers port.Identifiers
	Sender      courier.Sender
	Logger      *slog.Logger
}
