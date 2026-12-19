package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type BootOwners struct {
	reader *Reader
}

func NewBootOwners(
	reader *Reader,
) *BootOwners {
	return &BootOwners{reader: reader}
}

func (o *BootOwners) Standing(
	ctx context.Context,
	id domain.ExtensionID,
) (
	domain.BootOpStanding,
	error,
) {
	held, err := o.reader.Of(ctx, id)
	if err != nil {
		return domain.BootOpStanding{}, err
	}
	return domain.BootOpStanding{Name: held.Name, On: held.On, Approved: held.Approved}, nil
}
