package layerrule

import "slices"

const (
	apiEntryReason = "only internal.go and cmd import api"
	apiReason      = "api imports app/usecase, app/access, app/model and engine/bus (stream) only"
	apiRootPath    = "api"
	apiStreamPath  = "api/stream"
)

func apiEntryRule(
	from Place,
	to Place,
) string {
	entries := []Layer{LayerAPI, LayerRoot, LayerCommand}
	if to.Layer == LayerAPI && !slices.Contains(entries, from.Layer) {
		return apiEntryReason
	}
	return ""
}

func apiRule(
	from Place,
	to Place,
) string {
	streams := from.Path == apiRootPath || from.Path == apiStreamPath
	allowed := isFoundation(to) ||
		to.Layer == LayerAPI ||
		to.Layer == LayerModel ||
		isRootOf(to, LayerUsecase) ||
		isRootOf(to, LayerAccess) ||
		(streams && to.Path == busPath)
	if from.Layer != LayerAPI || allowed {
		return ""
	}
	return apiReason
}
