package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"
)

type profileBootOwners struct {
	reader profile.Reader
}

func NewBootOwners(
	reader profile.Reader,
) BootOwners {
	return &profileBootOwners{reader: reader}
}

func (o *profileBootOwners) Standing(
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
	return extension.BootOpStanding{ID: id, Name: held.Name, On: held.On, Approved: held.Approved}, nil
}
