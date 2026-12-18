package playbook

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func Job(
	name condition.Variant,
	when []script.Step,
	then []script.Check,
	given ...arrange.Fixture,
) verdict.Job {
	return verdict.Job{
		Case:     verdict.Case{ID: "UF-THR-03", Surface: kind.SurfaceShell, Variant: name},
		Scenario: scenario.Scenario{ID: "UF-THR-03", Given: given, When: when, Then: then},
	}
}
