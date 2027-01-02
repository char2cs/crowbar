package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
)

type DueCompanions interface {
	BringCompanions(
		ctx context.Context,
		req request.BringCompanions,
	) error
}
