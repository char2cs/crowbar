package removal

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
)

type deletion struct {
	folders port.DeleteFolders
	threads port.DeleteThreads
	remover port.DeleteEditor
}

func New(
	folders port.DeleteFolders,
	threads port.DeleteThreads,
	remover port.DeleteEditor,
) Deleter {
	return &deletion{folders: folders, threads: threads, remover: remover}
}
