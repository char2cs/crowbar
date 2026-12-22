package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/profile"
)

type profileCallDirectory struct {
	reader profile.Reader
}

func NewCallDirectory(
	reader profile.Reader,
) CallDirectory {
	return &profileCallDirectory{reader: reader}
}

func (d *profileCallDirectory) Standing(
	ctx context.Context,
	id extension.ID,
) (
	extension.ExtcallStanding,
	error,
) {
	held, err := d.reader.Of(ctx, id)
	if err != nil {
		return extension.ExtcallStanding{}, err
	}
	return extension.ExtcallStanding{
		Name:        held.Name,
		Description: held.Description,
		Enabled:     held.On,
		Granted:     held.Approved,
	}, nil
}
