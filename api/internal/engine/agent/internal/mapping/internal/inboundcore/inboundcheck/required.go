package inboundcheck

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func CheckRequired(
	d *descriptor.Descriptor,
	canonical string,
	channel descriptor.Channel,
	source payload.Payload[descriptor.Expr],
) error {
	for _, required := range d.EventRequired(canonical) {
		if source.String(source.Fields[required]) != "" {
			continue
		}
		if isNullDeltaText(canonical, required, source) {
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
	source payload.Payload[descriptor.Expr],
) bool {
	return required == "text" && isDelta(canonical) && source.IsNull(source.Fields[required])
}

func isDelta(canonical string) bool {
	switch canonical {
	case descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta:
		return true
	}
	return false
}
