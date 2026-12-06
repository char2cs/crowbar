package layerrule

import "slices"

const (
	ownRootReason = "an engine stage never imports its own root"
	leafReason    = "port and model are leaves and import domain only"
	siblingReason = "an engine never imports another engine; declare a port"
	outsideReason = "an engine reaches outside only through its ports"
	noEngineName  = ""
)

func ownRootRule(
	from Place,
	to Place,
) string {
	owner := from.owner()
	isStage := from.Layer == LayerEngine && owner != ""
	importsOwner := to.Layer == LayerEngine && to.Path == owner
	if isStage && importsOwner {
		return ownRootReason
	}
	return ""
}

func leafRule(
	from Place,
	to Place,
) string {
	leavesDomain := to.Layer != LayerDomain && !from.readsOwnModel(to)
	if from.isLeaf() && leavesDomain {
		return leafReason
	}
	return ""
}

func engineRule(
	from Place,
	to Place,
) string {
	if from.Layer != LayerEngine || from.engineName() == noEngineName {
		return ""
	}
	otherEngine := to.engineName() != from.engineName() && !from.parents(to)
	if to.Layer == LayerEngine && otherEngine {
		return siblingReason
	}
	if !slices.Contains([]Layer{LayerDomain, LayerCore, LayerEngine}, to.Layer) {
		return outsideReason
	}
	return ""
}
