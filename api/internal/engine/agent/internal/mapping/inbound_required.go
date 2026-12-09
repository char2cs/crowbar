package mapping

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func checkRequired(
	d *descriptor.Descriptor,
	canonical string,
	channel descriptor.Channel,
	fields descriptor.FieldMap,
	decoded map[string]any,
) error {
	for _, required := range d.EventRequired(canonical) {
		if String(decoded, fields[required]) != "" {
			continue
		}
		if isNullDeltaText(canonical, required, fields, decoded) {
			return fmt.Errorf("%w: %s text is null", ErrVariantMismatch, canonical)
		}
		return &RequiredFieldError{
			Descriptor: d.ID,
			Event:      canonical,
			Channel:    string(channel),
			Field:      required,
		}
	}
	return nil
}

func isNullDeltaText(
	canonical string,
	required string,
	fields descriptor.FieldMap,
	decoded map[string]any,
) bool {
	return required == "text" && isDelta(canonical) && IsNull(decoded, fields[required])
}

func isDelta(canonical string) bool {
	switch canonical {
	case descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta:
		return true
	}
	return false
}
