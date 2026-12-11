package thread

import (
	"github.com/google/uuid"
)

func checkCreate(
	req CreateRequest,
) error {
	if req.Space == "" {
		return ErrSpaceRequired
	}
	if _, err := uuid.Parse(req.ID); err != nil {
		return ErrIDInvalid
	}
	return checkSurface(req.Surface)
}
