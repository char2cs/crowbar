package rowwork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

type nobody struct {
	changed chan row.Ref
}

func Nobody() Source {
	return nobody{changed: make(chan row.Ref)}
}

func (nobody) WorkingFolders(
	context.Context,
	string,
) (
	[]string,
	error,
) {
	return nil, nil
}

func (n nobody) Changed() <-chan row.Ref {
	return n.changed
}
