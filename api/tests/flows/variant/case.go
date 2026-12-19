package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const caseNameSeparator = "/"

type Case struct {
	ID      scenario.ID
	Surface scenario.Surface
	Variant scenario.Variant
}

func (c Case) Name() string {
	return string(c.Surface) + caseNameSeparator + string(c.Variant)
}
