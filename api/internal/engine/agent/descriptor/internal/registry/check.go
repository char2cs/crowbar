package registry

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const parseRuleName = "parse"

func (r *registry) Validate(raw []byte) (
	*spec.Descriptor,
	[]RuleFailure,
) {
	return check(raw)
}

func check(raw []byte) (
	d *spec.Descriptor,
	failures []RuleFailure,
) {
	d, err := parse.Parse(raw)
	if err != nil {
		return nil, []RuleFailure{{Rule: parseRuleName, Err: err}}
	}
	for _, candidate := range rule.All() {
		if err := candidate.Check(d); err != nil {
			failures = append(failures, RuleFailure{Rule: candidate.Name(), Err: err})
		}
	}
	return d, failures
}
