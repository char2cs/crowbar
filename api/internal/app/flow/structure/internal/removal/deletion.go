package removal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
)

type deletion struct {
	folders port.DeleteFolders
	threads port.DeleteThreads
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
}

func New(
	folders port.DeleteFolders,
	threads port.DeleteThreads,
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
) Deleter {
	return &deletion{folders: folders, threads: threads, remover: remover}
}
