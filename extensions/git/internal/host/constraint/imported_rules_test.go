package constraint_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	rule "github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	constraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	domainconstraint "github.com/char2cs/crowbar/extensions/git/tests/fake/constraint"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type outcome = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func encodeFault(err error) types.Error {
	var fault domainfault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	if fault.Kind == domainfault.KindDeniedRefused {
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	}
	if fault.Kind == domainfault.KindFull {
		return types.ErrorFull()
	}
	return types.ErrorFailed(fault.Message)
}

func settled(err error) outcome {
	if err == nil {
		return cm.OK[outcome](struct{}{})
	}
	return cm.Err[outcome](encodeFault(err))
}

func targetOf(target witconstraints.Target) view.Target {
	if folder := target.Folder(); folder != nil {
		return view.Target{Kind: view.TargetFolder, ID: *folder}
	}
	return view.Target{}
}

func fakeRulesOf(rules []witconstraints.Constraint) (mapped []domainconstraint.Constraint) {
	for _, applied := range rules {
		mapped = append(mapped, domainconstraint.Constraint{On: applied.On.String(), Effect: applied.Effect.String(), Reason: applied.Reason, Then: applied.Then.Some()})
	}
	return mapped
}

func tableOf(source *domainconstraint.Fake) constraint.Imports {
	return constraint.Imports{
		Release: handover.Free,
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) outcome {
			return settled(source.Set(targetOf(target), fakeRulesOf(rules.Slice())))
		},
		Clear: func(target witconstraints.Target) outcome {
			return settled(source.Clear(targetOf(target)))
		},
	}
}

func TestSetEncodesMoveAndFileWriteRules(t *testing.T) {
	source := domainconstraint.NewConstraints(domainfault.NewFaults())
	constraints := constraint.New(tableOf(source))
	reparent := "git.reparent"
	rules := []rule.Rule{
		{On: scope.OnMove, Effect: scope.EffectRun, Then: reparent},
		{On: scope.OnFileWrite, Effect: scope.EffectDeny, Reason: "Read-only"},
	}
	requireEqual(t, constraints.Set("folder-1", rules), nil)
	requireEqual(t, source.Rules(view.Target{Kind: view.TargetFolder, ID: "folder-1"}), []domainconstraint.Constraint{
		{On: "move", Effect: "run", Then: &reparent},
		{On: "file-write", Effect: "deny", Reason: "Read-only"},
	})
}

func TestClearDropsTheRules(t *testing.T) {
	source := domainconstraint.NewConstraints(domainfault.NewFaults())
	constraints := constraint.New(tableOf(source))
	requireEqual(t, constraints.Set("folder-1", []rule.Rule{{On: scope.OnMove, Effect: scope.EffectRun}}), nil)
	requireEqual(t, constraints.Clear("folder-1"), nil)
	requireEqual(t, len(source.Rules(view.Target{Kind: view.TargetFolder, ID: "folder-1"})), 0)
}

func TestSetRejectsUnknownRulesBeforeTheHostIsCalled(t *testing.T) {
	cases := []struct {
		name string
		rule rule.Rule
	}{
		{"operation", rule.Rule{On: "copy", Effect: scope.EffectDeny}},
		{"effect", rule.Rule{On: scope.OnMove, Effect: "warn"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := domainconstraint.NewConstraints(domainfault.NewFaults())
			err := constraint.New(tableOf(source)).Set("folder-1", []rule.Rule{tc.rule})
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, problem.KindInvalid)
		})
	}
}

func TestRefusedSetBecomesAConstraintRefusal(t *testing.T) {
	faults := domainfault.NewFaults()
	faults.Inject(domainfault.CallConstraintsSet, domainfault.NewError(domainfault.KindDeniedRefused, "no fs grant"), 1)
	err := constraint.New(tableOf(domainconstraint.NewConstraints(faults))).Set("folder-1", nil)
	var refused veto.ConstraintRefusedError
	requireEqual(t, errors.As(err, &refused), true)
	requireEqual(t, refused.Reason, "no fs grant")
}

func TestHostFailuresMapToTheGuestContract(t *testing.T) {
	cases := []struct {
		name  string
		fault domainfault.Error
		want  problem.ErrorKind
	}{
		{"full", domainfault.NewError(domainfault.KindFull, "cap"), problem.KindFull},
		{"failed", domainfault.NewError(domainfault.KindFailed, "boom"), problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(domainfault.CallConstraintsClear, tc.fault, 1)
			err := constraint.New(tableOf(domainconstraint.NewConstraints(faults))).Clear("folder-1")
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
