package layerrule

import "slices"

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
	from Place,
	to Place,
) string {
	appLayers := []Layer{LayerApp, LayerRepository, LayerFlow, LayerUsecase, LayerAccess, LayerModel}
	if slices.Contains(appLayers, from.Layer) && to.Layer == LayerAPI {
		return appToAPIReason
	}
	return ""
}

func repositoryAllows(to Place) bool {
	return isFoundation(to) || to.Layer == LayerAdapter || to.Path == busPath
}

func flowAllows(to Place) bool {
	return isFoundation(to) || isRootOf(to, LayerRepository) || to.isEngineRoot()
}

func usecaseAllows(to Place) bool {
	layered := isRootOf(to, LayerFlow) || isRootOf(to, LayerRepository)
	return isFoundation(to) || to.Layer == LayerModel || layered || to.isEngineRoot()
}

func accessAllows(to Place) bool {
	named := to.Path == folderRepoPath || to.Path == toolsetFlowPath
	return isFoundation(to) || to.Layer == LayerModel || to.isEngineRoot() || named
}

func restrict(
	subject Layer,
	reason string,
	allows func(to Place) bool,
) rule {
	return func(
		from Place,
		to Place,
	) string {
		sameUnit := to.Layer == from.Layer && to.unit() == from.unit()
		exempt := from.Layer != subject || sameUnit
		if exempt || allows(to) {
			return ""
		}
		return reason
	}
}

func isFoundation(place Place) bool {
	return place.Layer == LayerDomain || place.Layer == LayerCore
}

func isRootOf(
	place Place,
	layer Layer,
) bool {
	return place.Layer == layer && place.isRoot()
}
