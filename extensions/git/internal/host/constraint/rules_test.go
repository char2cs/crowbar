package constraint_test

import (
	"errors"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	constraint "github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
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
	var fault fake.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fake.KindFull:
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

func targetOf(target witconstraints.Target) fake.Target {
	if folder := target.Folder(); folder != nil {
		return fake.Target{Kind: fake.TargetFolder, ID: *folder}
	}
	return fake.Target{}
}

func fakeRulesOf(rules []witconstraints.Constraint) (mapped []fake.Constraint) {
	for _, rule := range rules {
		mapped = append(mapped, fake.Constraint{On: rule.On.String(), Effect: rule.Effect.String(), Reason: rule.Reason, Then: rule.Then.Some()})
	}
	return mapped
}

func tableOf(source *fake.Constraints) constraint.Imports {
	return constraint.Imports{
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
	source := fake.NewConstraints(fake.NewFaults())
	constraints := constraint.New(tableOf(source))
	reparent := "git.reparent"
	rules := []rule.Rule{
		{On: scope.OnMove, Effect: scope.EffectRun, Then: reparent},
		{On: scope.OnFileWrite, Effect: scope.EffectDeny, Reason: "Read-only"},
	}
	requireEqual(t, constraints.Set("folder-1", rules), nil)
	requireEqual(t, source.Rules(fake.Target{Kind: fake.TargetFolder, ID: "folder-1"}), []fake.Constraint{
		{On: "move", Effect: "run", Then: &reparent},
		{On: "file-write", Effect: "deny", Reason: "Read-only"},
	})
}

func TestClearDropsTheRules(t *testing.T) {
	source := fake.NewConstraints(fake.NewFaults())
	constraints := constraint.New(tableOf(source))
	requireEqual(t, constraints.Set("folder-1", []rule.Rule{{On: scope.OnMove, Effect: scope.EffectRun}}), nil)
	requireEqual(t, constraints.Clear("folder-1"), nil)
	requireEqual(t, len(source.Rules(fake.Target{Kind: fake.TargetFolder, ID: "folder-1"})), 0)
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
			source := fake.NewConstraints(fake.NewFaults())
			err := constraint.New(tableOf(source)).Set("folder-1", []rule.Rule{tc.rule})
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, problem.KindInvalid)
		})
	}
}

func TestRefusedSetBecomesAConstraintRefusal(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallConstraintsSet, fake.NewError(fake.KindDeniedRefused, "no fs grant"), 1)
	err := constraint.New(tableOf(fake.NewConstraints(faults))).Set("folder-1", nil)
	var refused veto.ConstraintRefusedError
	requireEqual(t, errors.As(err, &refused), true)
	requireEqual(t, refused.Reason, "no fs grant")
}

func TestHostFailuresMapToTheGuestContract(t *testing.T) {
	cases := []struct {
		name  string
		fault fake.Error
		want  problem.ErrorKind
	}{
		{"full", fake.NewError(fake.KindFull, "cap"), problem.KindFull},
		{"failed", fake.NewError(fake.KindFailed, "boom"), problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(fake.CallConstraintsClear, tc.fault, 1)
			err := constraint.New(tableOf(fake.NewConstraints(faults))).Clear("folder-1")
			var failure problem.Error
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
