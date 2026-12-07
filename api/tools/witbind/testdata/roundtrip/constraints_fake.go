//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type constraintsFake struct{ v *Verifier }

func constraintList() []bindings.Constraint {
	return []bindings.Constraint{
		{On: bindings.ConstrainedOpMove, Effect: bindings.EffectDeny, Reason: "r", Then: ptr("t")},
		{On: bindings.ConstrainedOpFileWrite, Effect: bindings.EffectRun, Reason: "r2"},
	}
}

func (f constraintsFake) Set(
	_ context.Context,
	target bindings.Target,
	rules []bindings.Constraint,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	got := []any{target, rules}
	return replyUnit(f.v, "constraints.set", got, []any{bindings.TargetThread{Value: "t"}, constraintList()})
}

func (f constraintsFake) Clear(
	_ context.Context,
	target bindings.Target,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "constraints.clear", target, bindings.Target(bindings.TargetFolder{Value: "f"}))
}
