package codec

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/layout"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
)

func genEmitVariant(
	w *write.Emitter,
	geometry *layout.Layout,
	e *entry.Entry,
) {
	variant := geometry.Variant(e.Type)
	arms := layout.BranchesOf(e)
	if e.Lift {
		w.Function(text.SigLiftFlat, e, fmt.Sprintf(text.VariantLiftFlat, genLiftBranches(arms, genLiftFlatBranch), e.Key, variant.Shape.Flat))
		loadArm := genLoadMemBranch(variant.PayloadOffset)
		w.Function(text.SigLoadMem, e, fmt.Sprintf(text.VariantLoadMem, variant.Disc*genBitsPerByte, genLiftBranches(arms, loadArm), e.Key))
	}
	if e.Lower {
		header := layout.SwitchHeaderOf(e, arms)
		fallback := layout.FallbackOf(e)
		flatArm := genLowerFlatBranch(geometry, variant)
		memArm := genStoreMemBranch(variant)
		w.Function(text.SigLowerFlat, e, fmt.Sprintf(text.VariantLower, header, genLowerBranches(arms, flatArm), fallback))
		w.Function(text.SigStoreMem, e, fmt.Sprintf(text.VariantLower, header, genLowerBranches(arms, memArm), fallback))
	}
}

func genLiftBranches(
	arms []layout.Branch,
	lift func(layout.Branch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		builder.WriteString(lift(arm))
	}
	return builder.String()
}

func genLowerBranches(
	arms []layout.Branch,
	lower func(layout.Branch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		fmt.Fprintf(&builder, text.BranchLowerHead, arm.Label)
		builder.WriteString(lower(arm))
	}
	return builder.String()
}

func genLiftFlatBranch(arm layout.Branch) string {
	if arm.Payload == nil {
		return fmt.Sprintf(text.BranchLiftBare, arm.Disc, arm.Construct)
	}
	return fmt.Sprintf(text.BranchLiftPayloadFlat, arm.Disc, gotype.Key(arm.Payload), arm.Construct)
}

func genLoadMemBranch(offset int) func(layout.Branch) string {
	return func(arm layout.Branch) string {
		if arm.Payload == nil {
			return fmt.Sprintf(text.BranchLiftBare, arm.Disc, arm.Construct)
		}
		return fmt.Sprintf(text.BranchLiftPayloadMem, arm.Disc, gotype.Key(arm.Payload), offset, arm.Construct)
	}
}

func genLowerFlatBranch(
	geometry *layout.Layout,
	variant layout.VariantLayout,
) func(layout.Branch) string {
	return func(arm layout.Branch) string {
		source := fmt.Sprintf(text.BranchLowerDiscFlat, arm.Disc)
		padding := variant.Joined
		if arm.Payload != nil {
			source += fmt.Sprintf(text.BranchLowerPayFlat, gotype.Key(arm.Payload), arm.Expr)
			padding -= geometry.Shape(arm.Payload).Flat
		}
		if padding > 0 {
			source += fmt.Sprintf(text.BranchLowerPad, padding)
		}
		return source
	}
}

func genStoreMemBranch(variant layout.VariantLayout) func(layout.Branch) string {
	bits := variant.Disc * genBitsPerByte
	return func(arm layout.Branch) string {
		source := fmt.Sprintf(text.BranchLowerDiscMem, bits, bits, arm.Disc)
		if arm.Payload != nil {
			source += fmt.Sprintf(text.BranchLowerPayMem, gotype.Key(arm.Payload), variant.PayloadOffset, arm.Expr)
		}
		return source
	}
}
