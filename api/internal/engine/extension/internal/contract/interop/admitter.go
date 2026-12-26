package interop

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
)

type Admitter interface {
	Admits(
		ctx context.Context,
		subscriber extension.ID,
		name string,
	) (
		admitted bool,
		err error,
	)
}

func NewAdmitter(
	directory interopport.InteropDirectory,
	grants interopport.InteropGrants,
	providers interopport.InteropProviders,
	denied func(id extension.ID),
) Admitter {
	return newServed(directory, grants, providers, denied)
}
