package liverig

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func LiveJob(
	surface kind.Surface,
	name condition.Variant,
	given ...arrange.Fixture,
) verdict.Job {
	return verdict.Job{
		Case:       verdict.Case{ID: "UF-THR-03", Surface: surface, Variant: name},
		Scenario:   scenario.Scenario{ID: "UF-THR-03", Given: given},
		Repetition: 1,
	}
}
