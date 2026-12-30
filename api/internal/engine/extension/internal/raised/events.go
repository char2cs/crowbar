package raised

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
)

type Events struct {
	Keepers []courier.Keeper
	Starts  announce.Started
	Alarms  alarm.Setter
	Upkeep  alarm.Upkeep
}
