package constraint

import (
	"errors"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	hostconstraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"go.bytecodealliance.org/cm"
)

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

func tconstraintSettled(err error) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
	if err == nil {
		return cm.OK[cm.Result[witconstraints.Error, struct{}, witconstraints.Error]](struct{}{})
	}
	return cm.Err[cm.Result[witconstraints.Error, struct{}, witconstraints.Error]](tconstraintEncodeFault(err))
}

func tconstraintTargetOf(target witconstraints.Target) view.Target {
	if folder := target.Folder(); folder != nil {
		return view.Target{Kind: view.TargetFolder, ID: *folder}
	}
	return view.Target{}
}

func tconstraintFakeRulesOf(rules []witconstraints.Constraint) (mapped []Constraint) {
	for _, rule := range rules {
		mapped = append(mapped, Constraint{On: rule.On.String(), Effect: rule.Effect.String(), Reason: rule.Reason, Then: rule.Then.Some()})
	}
	return mapped
}

func Table(source *Fake) hostconstraint.Imports {
	return hostconstraint.Imports{
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
			return tconstraintSettled(source.Set(tconstraintTargetOf(target), tconstraintFakeRulesOf(rules.Slice())))
		},
		Clear: func(target witconstraints.Target) cm.Result[witconstraints.Error, struct{}, witconstraints.Error] {
			return tconstraintSettled(source.Clear(tconstraintTargetOf(target)))
		},
	}
}
