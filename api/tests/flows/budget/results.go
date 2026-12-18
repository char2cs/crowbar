package budget

import (
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
)

type Results struct {
	Cold    limit.Samples
	Slot    limit.Samples
	Install limit.Samples
}
