package verdict

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const caseNameSeparator = "/"

type Case struct {
	ID      kind.ID
	Surface kind.Surface
	Variant condition.Variant
}

func (c Case) Name() string {
	return string(c.Surface) + caseNameSeparator + string(c.Variant)
}
