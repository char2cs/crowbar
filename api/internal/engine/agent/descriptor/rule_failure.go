package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
)

type RuleFailure struct {
	Rule string
	Err  error
}

const parseRuleName = "parse"

func check(raw []byte) (
	d *Descriptor,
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
