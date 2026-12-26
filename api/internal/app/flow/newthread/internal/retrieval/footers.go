package retrieval

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	domainpull "github.com/char2cs/crowbar/api/internal/domain/extension/pull"
)

type Footers interface {
	Footer(
		ctx context.Context,
		in input.Retrieval,
	) (
		domainpull.Answer,
		error,
	)
}
