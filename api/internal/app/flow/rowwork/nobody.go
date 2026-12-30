package rowwork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/work"
)

type nobody struct{}

func Nobody() Source {
	return nobody{}
}

func (nobody) WorkingFolders(
	context.Context,
	string,
) (
	map[string]bool,
	error,
) {
	return nil, nil
}

func (nobody) Changed() <-chan work.Row {
	return nil
}
