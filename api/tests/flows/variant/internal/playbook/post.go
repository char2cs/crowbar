package playbook

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

func Post(
	action string,
) script.Step {
	return script.Step{Post: &invoke.Call{Action: action}}
}
