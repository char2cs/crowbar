package raised

import (
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	alarmstore "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type Ports struct {
	Identifiers port.Identifiers
	Spaces      portspace.Reader
	Folders     portfolder.Lister
	Alarms      alarmstore.Records
	Timer       broker.AlarmTimer
	Zone        clock.Zone
	Now         func() time.Time
	Sender      courier.Sender
	Logger      *slog.Logger
}
