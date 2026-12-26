package selection

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
)

func dialed(d *spec.Descriptor) bool {
	if d.Runtime.Transport != "api" {
		return false
	}
	delivery := d.Runtime.API.Delivery
	return delivery == api.DeliveryWebsocket || delivery == api.DeliveryHTTP
}

func dialedCarrier(d *spec.Descriptor) error {
	if d.Model != nil && !opensWithPlaceholder(d, "{model") {
		return text.Invalid(d.ID, "model is declared but no step sends {model} when it opens the session")
	}
	if d.Effort != nil && !opensWithPlaceholder(d, "{effort") {
		return text.Invalid(d.ID, "effort is declared but no step sends {effort} when it opens the session")
	}
	return nil
}

func opensWithPlaceholder(
	d *spec.Descriptor,
	placeholder string,
) bool {
	return slices.ContainsFunc(d.Events["prompt"].Fresh, func(step payload.CallStep) bool {
		return text.Mentions(step.Send, placeholder)
	})
}
