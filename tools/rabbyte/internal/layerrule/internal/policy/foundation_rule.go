package policy

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const (
	domainReason  = "domain imports nothing internal"
	coreReason    = "core imports domain and core only"
	adapterReason = "adapter imports domain and core only"
	adapterBase   = "adapter/store"
)

func onlyLayers(
	subject place.Layer,
	reason string,
	allowed ...place.Layer,
) rule {
	return func(
		from place.Place,
		to place.Place,
	) string {
		permitted := slices.Contains(allowed, to.Layer) || importsAncestor(from, to) || importsAdapterBase(from, to)
		if from.Layer != subject || permitted {
			return ""
		}
		return reason
	}
}

func importsAdapterBase(
	from place.Place,
	to place.Place,
) bool {
	fromAdapter := from.Layer == place.LayerAdapter && !isAdapterBase(from)
	return fromAdapter && to.Layer == place.LayerAdapter && isAdapterBase(to)
}

func isAdapterBase(spot place.Place) bool {
	return spot.Path == adapterBase || strings.HasPrefix(spot.Path, adapterBase+"/")
}

func importsAncestor(
	from place.Place,
	to place.Place,
) bool {
	sameLayer := from.Layer == to.Layer
	return sameLayer && strings.HasPrefix(from.Path, to.Path+"/")
}
