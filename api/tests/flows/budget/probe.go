package budget

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

type Probe interface {
	Rows() []limit.Row
	Measure(
		ctx context.Context,
	) (
		[]limit.Verdict,
		error,
	)
}
