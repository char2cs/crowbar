//go:build roundtrip

package contract

import (
	"context"

	rtconstraints "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/constraints"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type constraintsFake struct{ v *verify.Verifier }

func NewConstraints(v *verify.Verifier) rtconstraints.Host {
	return constraintsFake{v: v}
}

func constraintList() []rttypes.Constraint {
	return []rttypes.Constraint{
		{On: rttypes.ConstrainedOpMove, Effect: rttypes.EffectDeny, Reason: "r", Then: verify.Ptr("t")},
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
	return verify.ReplyUnit(f.v, "constraints.set", got, []any{rttypes.TargetThread{Value: "t"}, constraintList()})
}

func (f constraintsFake) Clear(
	_ context.Context,
	target rttypes.Target,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "constraints.clear", target, rttypes.Target(rttypes.TargetFolder{Value: "f"}))
}
