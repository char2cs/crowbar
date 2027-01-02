package relocation

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/family"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type treeMover struct {
	folders    port.MoveFolders
	threads    port.MoveThreads
	records    port.MoveRecords
	spaces     port.MoveSpaces
	extensions port.MoveExtensions
	owners     rule.Owners
	actions    port.MoveActions
	waits      port.MoveWaits
	family     family.Family
	working    threadview.Working
}

func New(
	folders port.MoveFolders,
	threads port.MoveThreads,
	records port.MoveRecords,
	spaces port.MoveSpaces,
	extensions port.MoveExtensions,
	owners rule.Owners,
	actions port.MoveActions,
	waits port.MoveWaits,
	working threadview.Working,
) Mover {
	return &treeMover{
		folders:    folders,
		threads:    threads,
		records:    records,
		spaces:     spaces,
		extensions: extensions,
		owners:     owners,
		actions:    actions,
		waits:      waits,
		family:     family.New(waits),
		working:    working,
	}
}
