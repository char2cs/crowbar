package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/held"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type bootStanding struct {
	reader held.Reader
}

func NewBootOwners(
	reader held.Reader,
) interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		extension.BootOpStanding,
		error,
	)
} {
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
