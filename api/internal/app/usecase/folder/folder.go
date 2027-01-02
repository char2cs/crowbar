package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
)

func New(
	reads reading.Reads,
	creates writing.Creates,
	renames writing.Renames,
	moves arrangement.Moves,
	orders arrangement.Orders,
	deletes arrangement.Deletes,
	icons reading.Icons,
) Usecase {
	return Usecase{
		Reader:   reading.New(reads, icons),
		Writer:   writing.New(creates, renames),
		Arranger: arrangement.New(moves, orders, deletes),
	}
}
