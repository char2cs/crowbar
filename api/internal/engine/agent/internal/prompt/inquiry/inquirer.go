package inquiry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
)

type Inquirer interface {
	Outcomes(
		ctx context.Context,
		threadID string,
		requestIDs []string,
	) (
		map[string]prompt.Outcome,
		error,
	)
}
