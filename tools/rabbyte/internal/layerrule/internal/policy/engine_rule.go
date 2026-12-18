package policy

import (
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const (
	ownRootReason = "an engine stage never imports its own root"
	leafReason    = "port and model are leaves and import domain only"
	siblingReason = "an engine never imports another engine; declare a port"
	outsideReason = "an engine reaches outside only through its ports"
	noEngineName  = ""
)

func ownRootRule(
	from place.Place,
	to place.Place,
) string {
	owner := from.Owner()
	isStage := from.Layer == place.LayerEngine && owner != ""
	importsOwner := to.Layer == place.LayerEngine && to.Path == owner
	if isStage && importsOwner {
		return ownRootReason
	}
	return ""
}

func leafRule(
	from place.Place,
	to place.Place,
) string {
	leavesDomain := to.Layer != place.LayerDomain && !from.ReadsOwnModel(to)
	if from.IsLeaf() && leavesDomain {
		return leafReason
	}
	return ""
}

func engineRule(
	from place.Place,
	to place.Place,
) string {
	if from.Layer != place.LayerEngine || from.EngineName() == noEngineName {
		return ""
	}
	otherEngine := to.EngineName() != from.EngineName() && !from.Parents(to)
	if to.Layer == place.LayerEngine && otherEngine {
		return siblingReason
	}
	if !slices.Contains([]place.Layer{place.LayerDomain, place.LayerCore, place.LayerEngine}, to.Layer) {
		return outsideReason
	}
	return ""
}
