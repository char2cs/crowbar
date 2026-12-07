package layerrule

import (
	"slices"
	"strings"
)

const (
	domainReason  = "domain imports nothing internal"
	coreReason    = "core imports domain and core only"
	adapterReason = "adapter imports domain and core only"
	adapterBase   = "adapter/store"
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
		permitted := slices.Contains(allowed, to.Layer) || importsAncestor(from, to) || importsAdapterBase(from, to)
		if from.Layer != subject || permitted {
			return ""
		}
		return reason
	}
}

func importsAdapterBase(
	from Place,
	to Place,
) bool {
	fromAdapter := from.Layer == LayerAdapter && !isAdapterBase(from)
	return fromAdapter && to.Layer == LayerAdapter && isAdapterBase(to)
}

func isAdapterBase(place Place) bool {
	return place.Path == adapterBase || strings.HasPrefix(place.Path, adapterBase+"/")
}

func importsAncestor(
	from Place,
	to Place,
) bool {
	sameLayer := from.Layer == to.Layer
	return sameLayer && strings.HasPrefix(from.Path, to.Path+"/")
}
