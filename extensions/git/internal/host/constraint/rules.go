package constraint

import (
	"errors"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

type Rules struct {
	imports Imports
}

func New(imports Imports) Rules {
	return Rules{imports: imports}
}

func (c Rules) Set(
	folder string,
	rules []lock.Rule,
) error {
	encoded, err := encodeRules(rules)
	if err != nil {
		return err
	}
	return c.settle(c.imports.Set(types.TargetFolder(folder), cm.ToList(encoded)))
}

func (c Rules) Clear(folder string) error {
	return c.settle(c.imports.Clear(types.TargetFolder(folder)))
}

func (c Rules) settle(outcome outcome) error {
	failure := outcome.Err()
	if failure == nil {
		return nil
	}
	decoded := wit.Error(*failure)
	var refused problem.Error
	if errors.As(decoded, &refused) && refused.Kind == problem.KindRefused {
		return lock.ConstraintRefusedError{Reason: refused.Message}
	}
	return decoded
}

func encodeRules(rules []lock.Rule) (
	encoded []types.Constraint,
	err error,
) {
	encoded = make([]types.Constraint, 0, len(rules))
	for _, rule := range rules {
		var next types.Constraint
		if next, err = encodeRule(rule); err != nil {
			return nil, err
		}
		encoded = append(encoded, next)
	}
	return encoded, nil
}

func encodeRule(rule lock.Rule) (
	encoded types.Constraint,
	err error,
) {
	operation, err := operationOf(rule.On)
	if err != nil {
		return types.Constraint{}, err
	}
	effect, err := effectOf(rule.Effect)
	if err != nil {
		return types.Constraint{}, err
	}
	encoded = types.Constraint{On: operation, Effect: effect, Reason: rule.Reason, Then: cm.None[string]()}
	if rule.Then != "" {
		encoded.Then = cm.Some(rule.Then)
	}
	return encoded, nil
}

func operationOf(on lock.RuleOn) (
	operation types.ConstrainedOp,
	err error,
) {
	switch on {
	case lock.OnMove:
		return types.ConstrainedOpMove, nil
	case lock.OnFileWrite:
		return types.ConstrainedOpFileWrite, nil
	}
	return 0, problem.Invalid("constraint: unknown rule operation " + string(on))
}

func effectOf(effect lock.Effect) (
	encoded types.Effect,
	err error,
) {
	switch effect {
	case lock.EffectRun:
		return types.EffectRun, nil
	case lock.EffectDeny:
		return types.EffectDeny, nil
	}
	return 0, problem.Invalid("constraint: unknown rule effect " + string(effect))
}
