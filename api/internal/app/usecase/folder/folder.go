package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrange"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/write"
)

func New(
	reads read.Reads,
	creates write.Creates,
	renames write.Renames,
	moves arrange.Moves,
	deletes arrange.Deletes,
	icons read.Icons,
) Usecase {
	return Usecase{
		Reader:   read.New(reads, icons),
		Writer:   write.New(creates, renames),
		Arranger: arrange.New(moves, deletes),
	}
}
