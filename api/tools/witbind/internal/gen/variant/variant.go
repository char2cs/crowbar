package variant

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	layoutpkg "github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/scalar"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
)

func Emit(
	w *writer.Writer,
	layout *layoutpkg.Layout,
	e *collect.Entry,
) {
	variant := layout.Variant(e.Type)
	arms := genBranchesOf(e)
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genVariantLiftFlat, genLiftBranches(arms, genLiftFlatBranch), e.Key, variant.Shape.Flat))
		loadArm := genLoadMemBranch(variant.PayloadOffset)
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genVariantLoadMem, variant.Disc*scalar.BitsPerByte, genLiftBranches(arms, loadArm), e.Key))
	}
	if e.Lower {
		header := genSwitchHeaderOf(e, arms)
		fallback := genFallbackOf(e)
		flatArm := genLowerFlatBranch(layout, variant)
		memArm := genStoreMemBranch(variant)
		w.Function(writer.SigLowerFlat, e, fmt.Sprintf(genVariantLower, header, genLowerBranches(arms, flatArm), fallback))
		w.Function(writer.SigStoreMem, e, fmt.Sprintf(genVariantLower, header, genLowerBranches(arms, memArm), fallback))
	}
}

func genLiftBranches(
	arms []variantBranch,
	lift func(variantBranch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		builder.WriteString(lift(arm))
	}
	return builder.String()
}

func genLowerBranches(
	arms []variantBranch,
	lower func(variantBranch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		fmt.Fprintf(&builder, genBranchLowerHead, arm.Label)
		builder.WriteString(lower(arm))
	}
	return builder.String()
}

func genLiftFlatBranch(arm variantBranch) string {
	if arm.Payload == nil {
		return fmt.Sprintf(genBranchLiftBare, arm.Disc, arm.Construct)
	}
	return fmt.Sprintf(genBranchLiftPayloadFlat, arm.Disc, typing.Call(typing.OpLiftFlat, typing.Key(arm.Payload)), arm.Construct)
}

func genLoadMemBranch(offset int) func(variantBranch) string {
	return func(arm variantBranch) string {
		if arm.Payload == nil {
			return fmt.Sprintf(genBranchLiftBare, arm.Disc, arm.Construct)
		}
		return fmt.Sprintf(genBranchLiftPayloadMem, arm.Disc, typing.Call(typing.OpLoadMem, typing.Key(arm.Payload)), offset, arm.Construct)
	}
}

func genLowerFlatBranch(
	layout *layoutpkg.Layout,
	variant layoutpkg.Variant,
) func(variantBranch) string {
	return func(arm variantBranch) string {
		text := fmt.Sprintf(genBranchLowerDiscFlat, arm.Disc)
		padding := variant.Joined
		if arm.Payload != nil {
			text += fmt.Sprintf(genBranchLowerPayFlat, typing.Call(typing.OpLowerFlat, typing.Key(arm.Payload)), arm.Expr)
			padding -= layout.Shape(arm.Payload).Flat
		}
		if padding > 0 {
			text += fmt.Sprintf(genBranchLowerPad, padding)
		}
		return text
	}
}

func genStoreMemBranch(variant layoutpkg.Variant) func(variantBranch) string {
	bits := variant.Disc * scalar.BitsPerByte
	return func(arm variantBranch) string {
		text := fmt.Sprintf(genBranchLowerDiscMem, bits, bits, arm.Disc)
		if arm.Payload != nil {
			text += fmt.Sprintf(genBranchLowerPayMem, typing.Call(typing.OpStoreMem, typing.Key(arm.Payload)), variant.PayloadOffset, arm.Expr)
		}
		return text
	}
}
