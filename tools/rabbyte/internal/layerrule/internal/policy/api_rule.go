package policy

import (
	"slices"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

const (
	apiEntryReason = "only internal.go and cmd import api"
	apiReason      = "api imports app/usecase, app/access, app/model and engine/bus (stream) only"
	apiRootPath    = "api"
	apiStreamPath  = "api/stream"
)

func apiEntryRule(
	from place.Place,
	to place.Place,
) string {
	entries := []place.Layer{place.LayerAPI, place.LayerRoot, place.LayerCommand}
	if to.Layer == place.LayerAPI && !slices.Contains(entries, from.Layer) {
		return apiEntryReason
	}
	return ""
}

func apiRule(
	from place.Place,
	to place.Place,
) string {
	streams := from.Path == apiRootPath || from.Path == apiStreamPath
	allowed := isFoundation(to) ||
		to.Layer == place.LayerAPI ||
		to.Layer == place.LayerModel ||
		isRootOf(to, place.LayerUsecase) ||
		isRootOf(to, place.LayerAccess) ||
		(streams && to.Path == busPath)
	if from.Layer != place.LayerAPI || allowed {
		return ""
	}
	return apiReason
}
