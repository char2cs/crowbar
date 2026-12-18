//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type constraintsFake struct{ v *Verifier }

func constraintList() []rttypes.Constraint {
	return []rttypes.Constraint{
		{On: rttypes.ConstrainedOpMove, Effect: rttypes.EffectDeny, Reason: "r", Then: ptr("t")},
		{On: rttypes.ConstrainedOpFileWrite, Effect: rttypes.EffectRun, Reason: "r2"},
	}
}

func (f constraintsFake) Set(
	_ context.Context,
	target rttypes.Target,
	rules []rttypes.Constraint,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	got := []any{target, rules}
	return replyUnit(f.v, "constraints.set", got, []any{rttypes.TargetThread{Value: "t"}, constraintList()})
}

func (f constraintsFake) Clear(
	_ context.Context,
	target rttypes.Target,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "constraints.clear", target, rttypes.Target(rttypes.TargetFolder{Value: "f"}))
}
