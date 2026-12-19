package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrange"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/write"
)

func New(
	reads read.Reads,
	creates write.Creates,
	renames write.Renames,
	moves arrange.Moves,
	deletes arrange.Deletes,
	iconFolders icon.IconFolders,
	iconExtensions icon.IconExtensions,
) Usecase {
	return Usecase{
		Reader:   read.New(reads, iconFolders),
		Writer:   write.New(creates, renames, icon.New(iconFolders, iconExtensions)),
		Arranger: arrange.New(moves, deletes),
	}
}
