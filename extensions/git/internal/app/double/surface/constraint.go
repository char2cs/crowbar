package surface

import (
	"errors"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	constraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"go.bytecodealliance.org/cm"
)

type tconstraintOutcome = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]

func tconstraintEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(fault.Message)
}

func tconstraintSettled(err error) tconstraintOutcome {
	if err == nil {
		return cm.OK[tconstraintOutcome](struct{}{})
	}
	return cm.Err[tconstraintOutcome](tconstraintEncodeFault(err))
}

func tconstraintTargetOf(target witconstraints.Target) view.Target {
	if folder := target.Folder(); folder != nil {
		return view.Target{Kind: view.TargetFolder, ID: *folder}
	}
	return view.Target{}
}

func tconstraintFakeRulesOf(rules []witconstraints.Constraint) (mapped []fakeconstraint.Constraint) {
	for _, rule := range rules {
		mapped = append(mapped, fakeconstraint.Constraint{On: rule.On.String(), Effect: rule.Effect.String(), Reason: rule.Reason, Then: rule.Then.Some()})
	}
	return mapped
}

func ConstraintTable(source *fakeconstraint.Constraints) constraint.Imports {
	return constraint.Imports{
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) tconstraintOutcome {
			return tconstraintSettled(source.Set(tconstraintTargetOf(target), tconstraintFakeRulesOf(rules.Slice())))
		},
		Clear: func(target witconstraints.Target) tconstraintOutcome {
			return tconstraintSettled(source.Clear(tconstraintTargetOf(target)))
		},
	}
}
