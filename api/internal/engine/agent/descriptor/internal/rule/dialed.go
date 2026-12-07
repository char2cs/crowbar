package rule

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func dialed(d *spec.Descriptor) bool {
	if d.Runtime.Transport != "api" {
		return false
	}
	delivery := d.Runtime.API.Delivery
	return delivery == spec.APIDeliveryWebsocket || delivery == spec.APIDeliveryHTTP
}

func dialedCarrier(d *spec.Descriptor) error {
	if d.Model != nil && !opensWithPlaceholder(d, "{model") {
		return invalid(d.ID, "model is declared but no step sends {model} when it opens the session")
	}
	if d.Effort != nil && !opensWithPlaceholder(d, "{effort") {
		return invalid(d.ID, "effort is declared but no step sends {effort} when it opens the session")
	}
	return nil
}

func opensWithPlaceholder(
	d *spec.Descriptor,
	placeholder string,
) bool {
	return slices.ContainsFunc(d.Events["prompt"].Fresh, func(step spec.CallStep) bool {
		return mentions(step.Send, placeholder)
	})
}
