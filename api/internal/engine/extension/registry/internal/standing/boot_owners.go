package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type BootOwners interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.BootOpStanding,
		error,
	)
}

type bootOwners struct {
	reader profile.Reader
}

func NewBootOwners(
	reader profile.Reader,
) BootOwners {
	return &bootOwners{reader: reader}
}

func (o *bootOwners) Standing(
	ctx context.Context,
	id extension.ID,
) (
	extension.BootOpStanding,
	error,
) {
	held, err := o.reader.Of(ctx, id)
	if err != nil {
		return extension.BootOpStanding{}, err
	}
	return extension.BootOpStanding{Name: held.Name, On: held.On, Approved: held.Approved}, nil
}
