package retire

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

func SpaceIDs(
	ctx context.Context,
	s *session.Session,
) (
	ids []string,
	err error,
) {
	var listed []struct {
		ID string `json:"id"`
	}
	if err = s.Client().Call(ctx, http.MethodGet, space.SpacesPath, nil, &listed); err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	for _, spaceID := range listed {
		ids = append(ids, spaceID.ID)
	}
	return ids, nil
}

func Retiring(
	ctx context.Context,
	s *session.Session,
	run func() error,
) (
	err error,
) {
	keep, err := SpaceIDs(ctx, s)
	if err != nil {
		return err
	}
	err = run()
	return errors.Join(err, retireSpaces(ctx, s, keep))
}
