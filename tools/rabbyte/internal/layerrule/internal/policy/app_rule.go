package policy

import (
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const (
	appToAPIReason   = "app never imports api"
	repositoryReason = "repository imports adapter, domain, core and engine/bus only"
	flowReason       = "flow imports repository and engine roots only"
	usecaseReason    = "usecase imports flow, repository and engine roots only, never another usecase"
	accessReason     = "access imports engine roots, repository/folder and flow/toolset only"
	busPath          = "engine/bus"
	folderRepoPath   = "app/repository/folder"
	toolsetFlowPath  = "app/flow/toolset"
)

func appToAPIRule(
	from place.Place,
	to place.Place,
) string {
	appLayers := []place.Layer{place.LayerApp, place.LayerRepository, place.LayerFlow, place.LayerUsecase, place.LayerAccess, place.LayerModel}
	if slices.Contains(appLayers, from.Layer) && to.Layer == place.LayerAPI {
		return appToAPIReason
	}
	return ""
}

func repositoryAllows(to place.Place) bool {
	return isFoundation(to) || to.Layer == place.LayerAdapter || to.Path == busPath
}

func flowAllows(to place.Place) bool {
	return isFoundation(to) || isRootOf(to, place.LayerRepository) || to.IsEngineRoot()
}

func usecaseAllows(to place.Place) bool {
	layered := isRootOf(to, place.LayerFlow) || isRootOf(to, place.LayerRepository)
	return isFoundation(to) || to.Layer == place.LayerModel || layered || to.IsEngineRoot()
}

func accessAllows(to place.Place) bool {
	named := to.Path == folderRepoPath || to.Path == toolsetFlowPath
	return isFoundation(to) || to.Layer == place.LayerModel || to.IsEngineRoot() || named
}

func restrict(
	subject place.Layer,
	reason string,
	allows func(to place.Place) bool,
) rule {
	return func(
		from place.Place,
		to place.Place,
	) string {
		sameUnit := to.Layer == from.Layer && to.Unit() == from.Unit()
		exempt := from.Layer != subject || sameUnit
		if exempt || allows(to) {
			return ""
		}
		return reason
	}
}

func isFoundation(spot place.Place) bool {
	return spot.Layer == place.LayerDomain || spot.Layer == place.LayerCore
}

func isRootOf(
	spot place.Place,
	layer place.Layer,
) bool {
	return spot.Layer == layer && spot.IsRoot()
}
