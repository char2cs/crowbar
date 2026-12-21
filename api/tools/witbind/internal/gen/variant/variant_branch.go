package variant

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genCaseLabel    = "case %s:"
	genDefaultLabel = "default:"
	genNilLabel     = "case v == nil:"
	genOkLabel      = "case !v.Failed:"
	genVariantValue = "c.Value"
	genOptionValue  = "*v"
	genResultOkVal  = "v.Ok"
	genResultErrVal = "v.Err"
	genCaseBare     = "v = %s{}"
	genCaseValue    = "v = %s{Value: p}"
	genNoneBuild    = "v = nil"
	genSomeBuild    = "v = &p"
	genOkBare       = "v = %s{}"
	genOkValue      = "v = %s{Ok: p}"
	genErrBare      = "v = %s{Failed: true}"
	genErrValue     = "v = %s{Err: p, Failed: true}"
)

type variantBranch struct {
	Disc      int
	Label     string
	Payload   *model.Type
	Expr      string
	Construct string
}

func genBranchesOf(e *collect.Entry) (arms []variantBranch) {
	cases := typing.CasesOf(e.Type)
	for index, current := range cases {
		arm := variantBranch{Disc: index, Payload: current.Payload}
		switch e.Type.Kind {
		case kind.Option:
			arm = genOptionBranch(arm)
		case kind.Result:
			arm = genResultBranch(arm, e.Go)
		case kind.Primitive, kind.Named, kind.Alias, kind.Record, kind.Variant, kind.Enum, kind.Flags, kind.Resource, kind.List, kind.Tuple, kind.Own, kind.Borrow:
			arm = genVariantBranch(arm, e.Go+typing.Exported(current.Name))
		}
		arms = append(arms, arm)
	}
	return arms
}

func genVariantBranch(
	arm variantBranch,
	name string,
) variantBranch {
	arm.Label = fmt.Sprintf(genCaseLabel, name)
	arm.Construct = fmt.Sprintf(genCaseBare, name)
	if arm.Payload != nil {
		arm.Expr = genVariantValue
		arm.Construct = fmt.Sprintf(genCaseValue, name)
	}
	return arm
}

func genOptionBranch(arm variantBranch) variantBranch {
	if arm.Payload == nil {
		arm.Label = genNilLabel
		arm.Construct = genNoneBuild
		return arm
	}
	arm.Label = genDefaultLabel
	arm.Expr = genOptionValue
	arm.Construct = genSomeBuild
	return arm
}

func genResultBranch(
	arm variantBranch,
	name string,
) variantBranch {
	if arm.Disc == 0 {
		arm.Label = genOkLabel
		arm.Expr = genResultOkVal
		arm.Construct = genResultConstruct(arm.Payload, genOkBare, genOkValue, name)
		return arm
	}
	arm.Label = genDefaultLabel
	arm.Expr = genResultErrVal
	arm.Construct = genResultConstruct(arm.Payload, genErrBare, genErrValue, name)
	return arm
}

func genResultConstruct(
	payload *model.Type,
	bare string,
	valued string,
	name string,
) string {
	if payload == nil {
		return fmt.Sprintf(bare, name)
	}
	return fmt.Sprintf(valued, name)
}

func genSwitchHeaderOf(
	e *collect.Entry,
	arms []variantBranch,
) string {
	if e.Type.Kind != kind.Variant {
		return genSwitchPlain
	}
	for _, arm := range arms {
		if arm.Payload != nil {
			return genSwitchBound
		}
	}
	return genSwitchWithValue
}

func genFallbackOf(e *collect.Entry) string {
	if e.Type.Kind != kind.Variant {
		return ""
	}
	return fmt.Sprintf(genVariantFallback, e.Key)
}
