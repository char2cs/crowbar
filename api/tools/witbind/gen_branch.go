package witbind

import "fmt"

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

type genBranch struct {
	Disc      int
	Label     string
	Payload   *WitType
	Expr      string
	Construct string
}

func genBranchesOf(e *genEntry) (arms []genBranch) {
	cases := genCasesOf(e.Type)
	for index, current := range cases {
		arm := genBranch{Disc: index, Payload: current.Payload}
		switch e.Type.Kind {
		case WitKindOption:
			arm = genOptionBranch(arm)
		case WitKindResult:
			arm = genResultBranch(arm, e.Go)
		case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags, WitKindResource, WitKindList, WitKindTuple, WitKindOwn, WitKindBorrow:
			arm = genVariantBranch(arm, e.Go+genExported(current.Name))
		}
		arms = append(arms, arm)
	}
	return arms
}

func genVariantBranch(
	arm genBranch,
	name string,
) genBranch {
	arm.Label = fmt.Sprintf(genCaseLabel, name)
	arm.Construct = fmt.Sprintf(genCaseBare, name)
	if arm.Payload != nil {
		arm.Expr = genVariantValue
		arm.Construct = fmt.Sprintf(genCaseValue, name)
	}
	return arm
}

func genOptionBranch(arm genBranch) genBranch {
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
	arm genBranch,
	name string,
) genBranch {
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
	payload *WitType,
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
	e *genEntry,
	arms []genBranch,
) string {
	if e.Type.Kind != WitKindVariant {
		return genSwitchPlain
	}
	for _, arm := range arms {
		if arm.Payload != nil {
			return genSwitchBound
		}
	}
	return genSwitchWithValue
}

func genFallbackOf(e *genEntry) string {
	if e.Type.Kind != WitKindVariant {
		return ""
	}
	return fmt.Sprintf(genVariantFallback, e.Key)
}
