package playbook

import "github.com/char2cs/crowbar/api/tests/flows/scenario/script"

func KeyPresses(
	count int,
) (
	steps []script.Step,
) {
	for range count {
		steps = append(steps, script.Step{Key: "k"})
	}
	return steps
}
