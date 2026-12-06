package layerrule

import "slices"

const (
	domainReason  = "domain imports nothing internal"
	coreReason    = "core imports domain only"
	adapterReason = "adapter imports domain and core only"
)

func onlyLayers(
	subject Layer,
	reason string,
	allowed ...Layer,
) rule {
	return func(
		from Place,
		to Place,
	) string {
		if from.Layer != subject || slices.Contains(allowed, to.Layer) {
			return ""
		}
		return reason
	}
}
