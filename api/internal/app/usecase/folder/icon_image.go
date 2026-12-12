package folder

import (
	"context"
	"fmt"
)

func (s *service) Icon(
	ctx context.Context,
	space string,
	id string,
) (
	image []byte,
	err error,
) {
	if err = requireSpaceAndID(space, id); err != nil {
		return nil, err
	}
	image, err = s.iconFolders.Icon(ctx, space, id)
	if err != nil {
		return nil, fmt.Errorf("folder: icon %s: %w", id, err)
	}
	return image, nil
}
