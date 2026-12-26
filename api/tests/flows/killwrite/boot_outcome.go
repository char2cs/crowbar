package killwrite

import (
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

type bootOutcome struct {
	commits int
	totals  world.Totals
	end     bootEnd
	err     error
}
