package structure

import "context"

type Delete struct {
	folders DeleteFolders
	threads DeleteThreads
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

func NewDelete(
	folders DeleteFolders,
	threads DeleteThreads,
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
) *Delete {
	return &Delete{folders: folders, threads: threads, remover: remover}
}
