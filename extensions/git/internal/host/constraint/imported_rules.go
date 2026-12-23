package constraint

import (
	"errors"

	rule "github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type importedRules struct {
	imports Imports
}

func New(imports Imports) Rules {
	return importedRules{imports: imports}
}

func (c importedRules) Set(
	folder string,
	rules []rule.Rule,
) error {
	encoded, err := encodeRules(rules)
	if err != nil {
		return err
	}
	return c.settle(c.imports.Set(types.TargetFolder(folder), cm.ToList(encoded)))
}

func (c importedRules) Clear(folder string) error {
	return c.settle(c.imports.Clear(types.TargetFolder(folder)))
}

func (c importedRules) settle(outcome outcome) error {
	failure := outcome.Err()
	if failure == nil {
		return nil
	}
	decoded := host.Error(c.imports.Release, *failure)
	var refused problem.Error
	if errors.As(decoded, &refused) && refused.Kind == problem.KindRefused {
		return veto.ConstraintRefusedError{Reason: refused.Message}
	}
	return decoded
}

func encodeRules(rules []rule.Rule) (
	encoded []types.Constraint,
	err error,
) {
	encoded = make([]types.Constraint, 0, len(rules))
	for _, applied := range rules {
		var next types.Constraint
		if next, err = encodeRule(applied); err != nil {
			return nil, err
		}
		encoded = append(encoded, next)
	}
	return encoded, nil
}

func encodeRule(applied rule.Rule) (
	encoded types.Constraint,
	err error,
) {
	operation, err := operationOf(applied.On)
	if err != nil {
		return types.Constraint{}, err
	}
	effect, err := effectOf(applied.Effect)
	if err != nil {
		return types.Constraint{}, err
	}
	encoded = types.Constraint{On: operation, Effect: effect, Reason: applied.Reason, Then: cm.None[string]()}
	if applied.Then != "" {
		encoded.Then = cm.Some(applied.Then)
	}
	return encoded, nil
}

func operationOf(on scope.RuleOn) (
	operation types.ConstrainedOp,
	err error,
) {
	switch on {
	case scope.OnMove:
		return types.ConstrainedOpMove, nil
	case scope.OnFileWrite:
		return types.ConstrainedOpFileWrite, nil
	}
	return 0, problem.Invalid("constraint: unknown rule operation " + string(on))
}

func effectOf(effect scope.Effect) (
	encoded types.Effect,
	err error,
) {
	switch effect {
	case scope.EffectRun:
		return types.EffectRun, nil
	case scope.EffectDeny:
		return types.EffectDeny, nil
	}
	return 0, problem.Invalid("constraint: unknown rule effect " + string(effect))
}
