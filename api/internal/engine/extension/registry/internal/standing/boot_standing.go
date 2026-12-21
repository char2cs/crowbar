package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type bootStanding struct {
	reader Reader
}

func NewBootOwners(
	reader Reader,
) BootOwners {
	return &bootStanding{reader: reader}
}

func (o *bootStanding) Standing(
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
