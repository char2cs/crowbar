package standing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CallDirectory struct {
	reader *Reader
}

func NewCallDirectory(
	reader *Reader,
) *CallDirectory {
	return &CallDirectory{reader: reader}
}

func (d *CallDirectory) Standing(
	ctx context.Context,
	id domain.ExtensionID,
) (
	domain.ExtcallStanding,
	error,
) {
	held, err := d.reader.Of(ctx, id)
	if err != nil {
		return domain.ExtcallStanding{}, err
	}
	return domain.ExtcallStanding{
		Name:        held.Name,
		Description: held.Description,
		Enabled:     held.On,
		Granted:     held.Approved,
	}, nil
}
