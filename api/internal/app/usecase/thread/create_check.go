package thread

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

func checkCreate(
	req newthread.CreateRequest,
) error {
	if req.Space == "" {
		return ErrSpaceRequired
	}
	if _, err := uuid.Parse(req.ID); err != nil {
		return ErrIDInvalid
	}
	return checkSurface(req.Surface)
}
