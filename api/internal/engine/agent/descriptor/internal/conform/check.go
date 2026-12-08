package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const parseRuleName = "parse"

func check(raw []byte) (
	*spec.Descriptor,
	[]ruleFailure,
) {
	descriptor, err := parse.Parse(raw)
	if err != nil {
		return nil, []ruleFailure{{name: parseRuleName, err: err}}
	}
	return descriptor, ruleFailures(descriptor)
}

func ruleFailures(descriptor *spec.Descriptor) (failures []ruleFailure) {
	for _, candidate := range rule.All() {
		if err := candidate.Check(descriptor); err != nil {
			failures = append(failures, ruleFailure{name: candidate.Name(), err: err})
		}
	}
	return failures
}
