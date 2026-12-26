package registry

import (
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const parseRuleName = "parse"

func (r *registry) Validate(raw []byte) (
	*spec.Descriptor,
	[]RuleFailure,
) {
	return parsedOnce(&r.mu, r.checked, raw, checking)()
}

func checking(raw []byte) func() (*spec.Descriptor, []RuleFailure) {
	held := slices.Clone(raw)
	return sync.OnceValues(func() (
		*spec.Descriptor,
		[]RuleFailure,
	) {
		return check(held)
	})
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
