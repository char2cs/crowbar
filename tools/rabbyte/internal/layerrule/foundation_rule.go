package layerrule

import (
	"slices"
	"strings"
)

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
		permitted := slices.Contains(allowed, to.Layer) || importsAncestor(from, to)
		if from.Layer != subject || permitted {
			return ""
		}
		return reason
	}
}

func importsAncestor(
	from Place,
	to Place,
) bool {
	sameLayer := from.Layer == to.Layer
	return sameLayer && strings.HasPrefix(from.Path, to.Path+"/")
}
