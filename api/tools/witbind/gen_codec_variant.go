package witbind

import (
	"fmt"
	"strings"
)

func genEmitVariant(
	w *genWriter,
	layout *genLayout,
	e *genEntry,
) {
	variant := layout.variant(e.Type)
	arms := genBranchesOf(e)
	if e.Lift {
		w.function(genSigLiftFlat, e, fmt.Sprintf(genVariantLiftFlat, genLiftBranches(arms, genLiftFlatBranch), e.Key, variant.Shape.Flat))
		loadArm := genLoadMemBranch(variant.PayloadOffset)
		w.function(genSigLoadMem, e, fmt.Sprintf(genVariantLoadMem, variant.Disc*genBitsPerByte, genLiftBranches(arms, loadArm), e.Key))
	}
	if e.Lower {
		header := genSwitchHeaderOf(e, arms)
		fallback := genFallbackOf(e)
		flatArm := genLowerFlatBranch(layout, variant)
		memArm := genStoreMemBranch(variant)
		w.function(genSigLowerFlat, e, fmt.Sprintf(genVariantLower, header, genLowerBranches(arms, flatArm), fallback))
		w.function(genSigStoreMem, e, fmt.Sprintf(genVariantLower, header, genLowerBranches(arms, memArm), fallback))
	}
}

func genLiftBranches(
	arms []genBranch,
	lift func(genBranch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		builder.WriteString(lift(arm))
	}
	return builder.String()
}

func genLowerBranches(
	arms []genBranch,
	lower func(genBranch) string,
) string {
	var builder strings.Builder
	for _, arm := range arms {
		fmt.Fprintf(&builder, genBranchLowerHead, arm.Label)
		builder.WriteString(lower(arm))
	}
	return builder.String()
}

func genLiftFlatBranch(arm genBranch) string {
	if arm.Payload == nil {
		return fmt.Sprintf(genBranchLiftBare, arm.Disc, arm.Construct)
	}
	return fmt.Sprintf(genBranchLiftPayloadFlat, arm.Disc, genKey(arm.Payload), arm.Construct)
}

func genLoadMemBranch(offset int) func(genBranch) string {
	return func(arm genBranch) string {
		if arm.Payload == nil {
			return fmt.Sprintf(genBranchLiftBare, arm.Disc, arm.Construct)
		}
		return fmt.Sprintf(genBranchLiftPayloadMem, arm.Disc, genKey(arm.Payload), offset, arm.Construct)
	}
}

func genLowerFlatBranch(
	layout *genLayout,
	variant genVariantLayout,
) func(genBranch) string {
	return func(arm genBranch) string {
		text := fmt.Sprintf(genBranchLowerDiscFlat, arm.Disc)
		padding := variant.Joined
		if arm.Payload != nil {
			text += fmt.Sprintf(genBranchLowerPayFlat, genKey(arm.Payload), arm.Expr)
			padding -= layout.shape(arm.Payload).Flat
		}
		if padding > 0 {
			text += fmt.Sprintf(genBranchLowerPad, padding)
		}
		return text
	}
}

func genStoreMemBranch(variant genVariantLayout) func(genBranch) string {
	bits := variant.Disc * genBitsPerByte
	return func(arm genBranch) string {
		text := fmt.Sprintf(genBranchLowerDiscMem, bits, bits, arm.Disc)
		if arm.Payload != nil {
			text += fmt.Sprintf(genBranchLowerPayMem, genKey(arm.Payload), variant.PayloadOffset, arm.Expr)
		}
		return text
	}
}
