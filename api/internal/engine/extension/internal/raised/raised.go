package raised

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/alarm"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	alarmstore "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/alarm"
)

func New(
	ports Ports,
) Events {
	writer, reader := alarmstore.New(ports.Alarms)
	setter, kept, upkeep := alarm.New(alarm.Ports{
		Writer:      writer,
		Reader:      reader,
		Timer:       ports.Timer,
		Zone:        ports.Zone,
		Now:         ports.Now,
		Identifiers: ports.Identifiers,
		Sender:      ports.Sender,
		Logger:      ports.Logger,
	})
	starts := announce.New(ports.Identifiers, announce.NewRows(ports.Spaces, ports.Folders), kept)
	return Events{Keepers: []courier.Keeper{starts, kept}, Starts: starts, Alarms: setter, Upkeep: upkeep}
}
