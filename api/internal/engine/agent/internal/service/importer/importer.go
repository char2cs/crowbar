package importer

import (
	"context"
)

type Importer interface {
	Put(
		ctx context.Context,
		imported ImportedThread,
	) error
	MintOwner(
		ctx context.Context,
		owner ImportedOwner,
	) error
}

func New(
	deps Deps,
) Importer {
	return importing{thread: deps.Thread}
}
